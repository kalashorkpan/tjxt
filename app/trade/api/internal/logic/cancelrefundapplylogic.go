// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CancelRefundApplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCancelRefundApplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelRefundApplyLogic {
	return &CancelRefundApplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CancelRefundApplyLogic) CancelRefundApply(req *types.RefundCancelDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
