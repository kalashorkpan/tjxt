// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDiscountDetailByOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDiscountDetailByOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountDetailByOrderLogic {
	return &QueryDiscountDetailByOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryDiscountDetailByOrder 查询订单指定优惠券的优惠明细（简化：返回总优惠）。
func (l *QueryDiscountDetailByOrderLogic) QueryDiscountDetailByOrder(req *types.OrderCouponDTO) (resp *types.CouponDiscountDTO, err error) {
	if len(req.CouponIds) == 0 {
		return &types.CouponDiscountDTO{}, nil
	}
	coupons, err := l.svcCtx.UserCouponModel.QueryCouponByUserCouponIds(l.ctx, req.CouponIds, UserCouponStatusUsed)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, c := range coupons {
		d := getDiscount(c.DiscountType)
		if d != nil {
			total += d.CalculateDiscount(c.ThresholdAmount+c.DiscountValue, c)
		}
	}
	firstId := int64(0)
	if len(coupons) > 0 {
		firstId = coupons[0].UserCouponId
	}
	return &types.CouponDiscountDTO{
		UserCouponId:   firstId,
		DiscountAmount: int(total),
	}, nil
}
