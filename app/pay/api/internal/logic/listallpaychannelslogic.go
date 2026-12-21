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

// ListAllPayChannels 查询所有使用中的支付渠道。
func (l *ListAllPayChannelsLogic) ListAllPayChannels() (resp []types.PayChannelDTO, err error) {
	channels, err := l.svcCtx.PayChannelModel.ListAllEnabled(l.ctx)
	if err != nil {
		return nil, err
	}
	resp = make([]types.PayChannelDTO, 0, len(channels))
	for _, c := range channels {
		resp = append(resp, types.PayChannelDTO{
			Id:   c.Id,
			Name: c.Name,
			Code: c.ChannelCode,
		})
	}
	return resp, nil
}
