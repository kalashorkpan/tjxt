// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveRefundApplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveRefundApplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveRefundApplyLogic {
	return &ApproveRefundApplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApproveRefundApplyLogic) ApproveRefundApply(req *types.ApproveFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
