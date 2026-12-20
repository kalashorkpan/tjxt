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

func (l *QueryIssuingCouponsLogic) QueryIssuingCoupons() (resp []types.CouponVO, err error) {
	// todo: add your logic here and delete this line

	return
}
