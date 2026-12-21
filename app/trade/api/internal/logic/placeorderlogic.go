// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"encoding/json"

	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type PlaceOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPlaceOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlaceOrderLogic {
	return &PlaceOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PlaceOrder 下单：生成订单 + 明细（含优惠抵扣），删除购物车，核销优惠券。
func (l *PlaceOrderLogic) PlaceOrder(req *types.PlaceOrderDTO) (resp *types.PlaceOrderResultVO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	if len(req.CourseIds) == 0 {
		return nil, errcode.New("你还没有选好课程")
	}
	if req.OrderId == 0 {
		return nil, errcode.New("订单id不能为空")
	}

	// 1.查询课程并校验上架
	courses, err := getOnShelfCourses(l.ctx, l.svcCtx, req.CourseIds)
	if err != nil {
		return nil, err
	}

	// 2.计算金额
	var totalAmount int64
	for _, c := range courses {
		totalAmount += c.GetPrice()
	}

	// 2.1 计算优惠金额（对齐 Java queryDiscountDetailByOrder）
	var discountAmount int64
	discountDetail := make(map[int64]int64)
	if len(req.CouponIds) > 0 {
		orderCourses := make([]*promotionservice.OrderCourse, 0, len(courses))
		for _, c := range courses {
			orderCourses = append(orderCourses, &promotionservice.OrderCourse{
				CourseId: c.GetId(),
				CateId:   c.GetThirdCateId(),
				Price:    c.GetPrice(),
			})
		}
		discount, err := l.svcCtx.PromotionRpc.QueryDiscountDetailByOrder(l.ctx, &promotionservice.QueryDiscountDetailByOrderReq{
			Courses:   orderCourses,
			CouponIds: req.CouponIds,
		})
		if err != nil {
			l.Errorf("查询优惠明细失败 err=%v", err)
		} else {
			discountAmount = discount.GetDiscountAmount()
			for _, dd := range discount.GetDiscountDetail() {
				discountDetail[dd.GetCourseId()] = dd.GetDiscount()
			}
		}
	}
	realAmount := totalAmount - discountAmount

	// 3.封装订单
	var couponIdsStr sql.NullString
	if len(req.CouponIds) > 0 {
		if b, err := json.Marshal(req.CouponIds); err == nil {
			couponIdsStr = sql.NullString{String: string(b), Valid: true}
		}
	}

	order := &model.Order{
		Id:             req.OrderId,
		UserId:         userId,
		Status:         OrderStatusNoPay,
		Message:        orderStatusProgress[OrderStatusNoPay],
		TotalAmount:    totalAmount,
		RealAmount:     realAmount,
		DiscountAmount: discountAmount,
		CouponIds:      couponIdsStr,
		Creater:        userId,
		Updater:        userId,
	}

	// 4.封装订单明细
	details := make([]*model.OrderDetail, 0, len(courses))
	for _, c := range courses {
		discountValue := discountDetail[c.GetId()]
		detail := &model.OrderDetail{
			Id:             snowflakeNext(),
			OrderId:        req.OrderId,
			UserId:         userId,
			CourseId:       c.GetId(),
			Price:          c.GetPrice(),
			Name:           c.GetName(),
			CoverUrl:       c.GetCoverUrl(),
			ValidDuration:  toNullInt64(c.GetValidDuration()),
			DiscountAmount: discountValue,
			RealPayAmount:  c.GetPrice() - discountValue,
			Status:         OrderStatusNoPay,
			Creater:        userId,
			Updater:        userId,
		}
		details = append(details, detail)
	}

	// 5.写入订单 + 明细（明细批量插入）
	if _, err := l.svcCtx.OrderModel.Insert(l.ctx, order); err != nil {
		return nil, errcode.New("下单失败")
	}
	if err := l.svcCtx.OrderDetailModel.InsertBatch(l.ctx, details); err != nil {
		return nil, errcode.New("下单失败")
	}

	// 6.删除购物车
	_ = l.svcCtx.CartModel.DeleteByUserAndCourseIds(l.ctx, userId, req.CourseIds)

	// 7.核销优惠券（对齐 Java writeOffCoupon；失败不阻断下单，记日志降级）
	if len(req.CouponIds) > 0 {
		if _, err := l.svcCtx.PromotionRpc.WriteOffCoupon(l.ctx, &promotionservice.WriteOffCouponReq{
			CouponIds: req.CouponIds,
		}); err != nil {
			l.Errorf("核销优惠券失败，couponIds=%v err=%v", req.CouponIds, err)
		}
	}

	// 8.构建下单结果
	return &types.PlaceOrderResultVO{
		OrderId:    req.OrderId,
		PayAmount:  realAmount,
		PayOutTime: nowUnix() + int64(l.svcCtx.Config.Trade.PayOrderTTLMinutes)*60,
		Status:     OrderStatusNoPay,
	}, nil
}

// toNullInt64 将 int64 转为 sql.NullInt64（0 视为无效，对齐 Java 中 validDuration 可空）。
func toNullInt64(v int64) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: v, Valid: true}
}
