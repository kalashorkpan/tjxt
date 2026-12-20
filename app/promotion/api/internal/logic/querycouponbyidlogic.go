// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCouponByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCouponByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCouponByIdLogic {
	return &QueryCouponByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCouponByIdLogic) QueryCouponById() (resp *types.CouponDetailVO, err error) {
	// todo: add your logic here and delete this line

	return
}
