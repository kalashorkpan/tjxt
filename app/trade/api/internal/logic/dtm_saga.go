package logic

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/dtmx"

	"github.com/dtm-labs/dtm/client/dtmcli"
	"github.com/zeromicro/go-zero/core/logx"
)

// OrderSagaPayload 下单 SAGA 分支携带的数据（action 与 compensate 共用）。
type OrderSagaPayload struct {
	OrderId     int64           `json:"orderId"`
	UserId      int64           `json:"userId"`
	CourseIds   []int64         `json:"courseIds"`
	CouponIds   []int64         `json:"couponIds"`
	TotalAmount int64           `json:"totalAmount"`
	RealAmount  int64           `json:"realAmount"`
	DiscountAmt int64           `json:"discountAmt"`
	Details     []DetailPayload `json:"details"`
}

type DetailPayload struct {
	Id             int64 `json:"id"`
	CourseId       int64 `json:"courseId"`
	Price          int64 `json:"price"`
	ValidDuration  int64 `json:"validDuration"`
	DiscountAmount int64 `json:"discountAmount"`
	RealPayAmount  int64 `json:"realPayAmount"`
	Name           string `json:"name"`
	CoverUrl       string `json:"coverUrl"`
}

// SubmitOrderSaga 提交下单 SAGA 事务。
// 分支1：创建订单（含明细、删购物车），补偿：删除订单（含明细）。
// 分支2：核销优惠券，补偿：退还优惠券。
func SubmitOrderSaga(ctx context.Context, svcCtx *svc.ServiceContext, p *OrderSagaPayload) error {
	gid := dtmx.NewGid()
	base := svcCtx.Config.Dtm.CallbackBaseUrl

	saga := dtmcli.NewSaga(svcCtx.Config.Dtm.Server, gid).
		Add(
			dtmx.BranchURL(base, "/dtm/order/create"),
			dtmx.BranchURL(base, "/dtm/order/compensate"),
			p,
		).
		Add(
			dtmx.BranchURL(base, "/dtm/coupon/writeoff"),
			dtmx.BranchURL(base, "/dtm/coupon/refund"),
			p,
		)
	logx.WithContext(ctx).Infof("提交下单 SAGA gid=%s orderId=%d", gid, p.OrderId)
	return saga.Submit()
}

// OrderCreate 订单创建分支（barrier 守卫）。幂等：重复调用直接跳过。
func OrderCreate(svcCtx *svc.ServiceContext, bb *dtmcli.BranchBarrier, p *OrderSagaPayload) error {
	return bb.CallWithDB(svcCtx.DB, func(tx *sql.Tx) error {
		// 1. 插入订单
		orderSQL := fmt.Sprintf(
			"INSERT INTO `order` (`id`,`user_id`,`status`,`message`,`total_amount`,`real_amount`,`discount_amount`,`coupon_ids`,`creater`,`updater`) VALUES (?,?,?,?,?,?,?,?,?,?)")
		var couponIds interface{}
		if len(p.CouponIds) > 0 {
			if b, err := marshalCouponIds(p.CouponIds); err == nil {
				couponIds = string(b)
			}
		}
		if _, err := tx.Exec(orderSQL, p.OrderId, p.UserId, OrderStatusNoPay, orderStatusProgress[OrderStatusNoPay],
			p.TotalAmount, p.RealAmount, p.DiscountAmt, couponIds, p.UserId, p.UserId); err != nil {
			return err
		}

		// 2. 批量插入明细
		detailSQL := fmt.Sprintf(
			"INSERT INTO `order_detail` (`id`,`order_id`,`user_id`,`course_id`,`price`,`name`,`cover_url`,`valid_duration`,`discount_amount`,`real_pay_amount`,`status`,`creater`,`updater`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)")
		for _, d := range p.Details {
			var valid interface{}
			if d.ValidDuration > 0 {
				valid = d.ValidDuration
			}
			if _, err := tx.Exec(detailSQL, d.Id, p.OrderId, p.UserId, d.CourseId, d.Price, d.Name, d.CoverUrl,
				valid, d.DiscountAmount, d.RealPayAmount, OrderStatusNoPay, p.UserId, p.UserId); err != nil {
				return err
			}
		}

		// 3. 删除购物车（补偿时不恢复购物车，简化：购物车删除为幂等副作用）
		if len(p.CourseIds) > 0 {
			delSQL := "DELETE FROM `cart` WHERE `user_id` = ? AND `course_id` IN (" + placeholders(len(p.CourseIds)) + ")"
			args := []interface{}{p.UserId}
			for _, id := range p.CourseIds {
				args = append(args, id)
			}
			if _, err := tx.Exec(delSQL, args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// OrderCompensate 订单补偿分支（barrier 守卫）。删除订单与明细。
func OrderCompensate(svcCtx *svc.ServiceContext, bb *dtmcli.BranchBarrier, p *OrderSagaPayload) error {
	return bb.CallWithDB(svcCtx.DB, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM `order_detail` WHERE `order_id` = ?", p.OrderId); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM `order` WHERE `id` = ?", p.OrderId); err != nil {
			return err
		}
		return nil
	})
}

// CouponWriteOff 优惠券核销分支。promotion 侧按 status 过滤，天然幂等。
func CouponWriteOff(ctx context.Context, svcCtx *svc.ServiceContext, p *OrderSagaPayload) error {
	if len(p.CouponIds) == 0 {
		return nil
	}
	_, err := svcCtx.PromotionRpc.WriteOffCoupon(ctx, &promotionservice.WriteOffCouponReq{CouponIds: p.CouponIds})
	return err
}

// CouponRefund 优惠券退还分支（补偿）。promotion 侧按 status 过滤，天然幂等。
func CouponRefund(ctx context.Context, svcCtx *svc.ServiceContext, p *OrderSagaPayload) error {
	if len(p.CouponIds) == 0 {
		return nil
	}
	_, err := svcCtx.PromotionRpc.RefundCoupon(ctx, &promotionservice.RefundCouponReq{CouponIds: p.CouponIds})
	return err
}

// marshalCouponIds 序列化优惠券 id 列表为 JSON 字符串。
func marshalCouponIds(ids []int64) ([]byte, error) {
	return json.Marshal(ids)
}

// placeholders 生成 n 个 ? 占位符，逗号分隔。
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}
