// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyRefundLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyRefundLogic {
	return &ApplyRefundLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApplyRefundLogic) ApplyRefund(req *types.RefundApplyDTO) (resp *types.RefundResultDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
