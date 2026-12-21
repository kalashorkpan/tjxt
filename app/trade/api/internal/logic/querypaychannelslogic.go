// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/rpc/client/payservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPayChannelsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPayChannelsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPayChannelsLogic {
	return &QueryPayChannelsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryPayChannels 查询支付渠道列表（调 pay 服务）。
func (l *QueryPayChannelsLogic) QueryPayChannels() (resp []types.PayChannelVO, err error) {
	channels, err := l.svcCtx.PayRpc.ListPayChannels(l.ctx, &payservice.ListPayChannelsReq{})
	if err != nil {
		return nil, err
	}
	resp = make([]types.PayChannelVO, 0, len(channels.GetList()))
	for _, c := range channels.GetList() {
		resp = append(resp, types.PayChannelVO{
			Id:              c.GetId(),
			Name:            c.GetName(),
			ChannelCode:     c.GetChannelCode(),
			ChannelPriority: c.GetChannelPriority(),
			ChannelIcon:     c.GetChannelIcon(),
		})
	}
	return resp, nil
}
