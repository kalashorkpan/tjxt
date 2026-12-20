// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundDetailByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundDetailByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundDetailByIdLogic {
	return &QueryRefundDetailByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryRefundDetailByIdLogic) QueryRefundDetailById() (resp *types.RefundApplyVO, err error) {
	// todo: add your logic here and delete this line

	return
}
