// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryIssuingCouponsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryIssuingCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryIssuingCouponsLogic {
	return &QueryIssuingCouponsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryIssuingCoupons 查询发放中的优惠券。
func (l *QueryIssuingCouponsLogic) QueryIssuingCoupons() (resp []types.CouponVO, err error) {
	coupons, err := l.svcCtx.CouponModel.FindByPage(l.ctx, CouponStatusIssued, 0, 100)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CouponVO, 0, len(coupons))
	for _, c := range coupons {
		resp = append(resp, types.CouponVO{
			Id:       c.Id,
			Name:     c.Name,
			Type:     int(c.DiscountType),
			Discount: int(c.DiscountValue),
			Status:   int(c.Status),
		})
	}
	return resp, nil
}
