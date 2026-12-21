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

	// 5.组装 SAGA payload（订单 + 明细 + 优惠券）
	payload := &OrderSagaPayload{
		OrderId:     req.OrderId,
		UserId:      userId,
		CourseIds:   req.CourseIds,
		CouponIds:   req.CouponIds,
		TotalAmount: totalAmount,
		RealAmount:  realAmount,
		DiscountAmt: discountAmount,
		Details:     make([]DetailPayload, 0, len(details)),
	}
	for _, d := range details {
		payload.Details = append(payload.Details, DetailPayload{
			Id:             d.Id,
			CourseId:       d.CourseId,
			Price:          d.Price,
			ValidDuration:  nullInt64ToInt64(d.ValidDuration),
			DiscountAmount: d.DiscountAmount,
			RealPayAmount:  d.RealPayAmount,
			Name:           d.Name,
			CoverUrl:       d.CoverUrl,
		})
	}

	// 6.提交 DTM SAGA：订单创建（含明细/购物车）+ 优惠券核销，失败自动补偿
	if err := SubmitOrderSaga(l.ctx, l.svcCtx, payload); err != nil {
		l.Errorf("提交下单 SAGA 失败 orderId=%d err=%v", req.OrderId, err)
		// SAGA 提交失败（DTM 不可用）时降级为本地直写，保证下单主链路可用
		if localErr := l.fallbackLocalPlaceOrder(order, details, userId, req.CourseIds); localErr != nil {
			return nil, errcode.New("下单失败")
		}
	}

	// 7.构建下单结果
	return &types.PlaceOrderResultVO{
		OrderId:    req.OrderId,
		PayAmount:  realAmount,
		PayOutTime: nowUnix() + int64(l.svcCtx.Config.Trade.PayOrderTTLMinutes)*60,
		Status:     OrderStatusNoPay,
	}, nil
}

// fallbackLocalPlaceOrder DTM 不可用时的降级：本地事务直写订单 + 明细 + 删购物车 + 核销券。
func (l *PlaceOrderLogic) fallbackLocalPlaceOrder(order *model.Order, details []*model.OrderDetail, userId int64, courseIds []int64) error {
	if _, err := l.svcCtx.OrderModel.Insert(l.ctx, order); err != nil {
		return err
	}
	if err := l.svcCtx.OrderDetailModel.InsertBatch(l.ctx, details); err != nil {
		return err
	}
	_ = l.svcCtx.CartModel.DeleteByUserAndCourseIds(l.ctx, userId, courseIds)
	if len(order.CouponIds.String) > 0 {
		// 解析 couponIds 走 RPC 核销（降级路径，失败不阻断）
		var couponIds []int64
		if json.Unmarshal([]byte(order.CouponIds.String), &couponIds) == nil && len(couponIds) > 0 {
			if _, err := l.svcCtx.PromotionRpc.WriteOffCoupon(l.ctx, &promotionservice.WriteOffCouponReq{CouponIds: couponIds}); err != nil {
				l.Errorf("降级核销优惠券失败 err=%v", err)
			}
		}
	}
	return nil
}

// toNullInt64 将 int64 转为 sql.NullInt64（0 视为无效，对齐 Java 中 validDuration 可空）。
func toNullInt64(v int64) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: v, Valid: true}
}
