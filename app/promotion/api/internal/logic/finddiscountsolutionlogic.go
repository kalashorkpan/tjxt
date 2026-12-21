// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindDiscountSolutionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFindDiscountSolutionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindDiscountSolutionLogic {
	return &FindDiscountSolutionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FindDiscountSolution 查询可用优惠方案（每个可用券的优惠金额）。
func (l *FindDiscountSolutionLogic) FindDiscountSolution(req *types.OrderCourseListDTO) (resp []types.CouponDiscountDTO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	// 计算订单总价（分）
	var total int64
	for _, c := range req.Items {
		total += int64(c.Price * 100)
	}
	// 查询我的可用优惠券
	coupons, err := l.svcCtx.UserCouponModel.QueryMyCoupons(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CouponDiscountDTO, 0, len(coupons))
	for _, c := range coupons {
		d := getDiscount(c.DiscountType)
		if d == nil || !d.CanUse(total, c) {
			continue
		}
		amount := d.CalculateDiscount(total, c)
		resp = append(resp, types.CouponDiscountDTO{
			UserCouponId:   c.UserCouponId,
			DiscountAmount: int(amount),
		})
	}
	return resp, nil
}
