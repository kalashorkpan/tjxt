// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllPayChannelsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAllPayChannelsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllPayChannelsLogic {
	return &ListAllPayChannelsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAllPayChannelsLogic) ListAllPayChannels() (resp []types.PayChannelDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
