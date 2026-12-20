// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyCouponPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyCouponPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyCouponPageLogic {
	return &QueryMyCouponPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMyCouponPageLogic) QueryMyCouponPage(req *types.UserCouponQuery) (resp *types.CouponPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
