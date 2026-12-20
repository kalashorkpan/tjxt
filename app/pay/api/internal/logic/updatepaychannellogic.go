// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePayChannelLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePayChannelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePayChannelLogic {
	return &UpdatePayChannelLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePayChannelLogic) UpdatePayChannel(req *types.PayChannelDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
