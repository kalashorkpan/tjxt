// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefundCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefundCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundCouponLogic {
	return &RefundCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefundCouponLogic) RefundCoupon(req *types.CouponIdsDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
