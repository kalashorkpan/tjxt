// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCouponByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCouponByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCouponByPageLogic {
	return &QueryCouponByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCouponByPageLogic) QueryCouponByPage(req *types.CouponQuery) (resp *types.CouponPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
