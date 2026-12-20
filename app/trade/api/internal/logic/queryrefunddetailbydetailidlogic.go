// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundDetailByDetailIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundDetailByDetailIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundDetailByDetailIdLogic {
	return &QueryRefundDetailByDetailIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryRefundDetailByDetailIdLogic) QueryRefundDetailByDetailId() (resp *types.RefundApplyVO, err error) {
	// todo: add your logic here and delete this line

	return
}
