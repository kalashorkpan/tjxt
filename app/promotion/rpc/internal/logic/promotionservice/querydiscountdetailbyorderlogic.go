package promotionservicelogic

import (
	"context"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDiscountDetailByOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryDiscountDetailByOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountDetailByOrderLogic {
	return &QueryDiscountDetailByOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryDiscountDetailByOrder 根据订单查询优惠明细（对齐 Java DiscountServiceImpl.queryDiscountDetailByOrder）。
func (l *QueryDiscountDetailByOrderLogic) QueryDiscountDetailByOrder(in *promotion.QueryDiscountDetailByOrderReq) (*promotion.QueryDiscountDetailByOrderResp, error) {
	// 转订单课程
	courses := make([]orderCourse, 0, len(in.GetCourses()))
	for _, c := range in.GetCourses() {
		courses = append(courses, orderCourse{
			CourseId: c.GetCourseId(),
			CateId:   c.GetCateId(),
			Price:    c.GetPrice(),
		})
	}

	// 1. 查询用户优惠券（未使用）
	coupons, err := l.svcCtx.UserCouponModel.QueryCouponByUserCouponIds(l.ctx, in.GetCouponIds(), UserCouponStatusUnused)
	if err != nil {
		return nil, err
	}
	if len(coupons) == 0 {
		return &promotion.QueryDiscountDetailByOrderResp{}, nil
	}

	// 2. 查询优惠券对应的课程
	couponMap := findAvailableCoupon(l.ctx, l.svcCtx, coupons, courses)
	if len(couponMap) == 0 {
		return &promotion.QueryDiscountDetailByOrderResp{}, nil
	}

	// 3. 计算优惠明细
	dto := calculateSolutionDiscount(couponMap, courses, coupons)

	// 4. 组装返回
	return &promotion.QueryDiscountDetailByOrderResp{
		UserCouponIds:  dto.UserCouponIds,
		Rules:          dto.Rules,
		DiscountAmount: dto.DiscountAmount,
		DiscountDetail: dto.DiscountDetail,
	}, nil
}
