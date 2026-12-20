// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundApplyByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundApplyByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundApplyByPageLogic {
	return &QueryRefundApplyByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryRefundApplyByPageLogic) QueryRefundApplyByPage(req *types.RefundApplyPageQuery) (resp *types.RefundApplyPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
