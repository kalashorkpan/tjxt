package payservicelogic

import (
	"context"

	"tianji/app/pay/rpc/internal/svc"
	"tianji/app/pay/rpc/pay"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPayChannelsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPayChannelsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPayChannelsLogic {
	return &ListPayChannelsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListPayChannels 查询所有使用中的支付渠道。
func (l *ListPayChannelsLogic) ListPayChannels(in *pay.ListPayChannelsReq) (*pay.ListPayChannelsResp, error) {
	channels, err := l.svcCtx.PayChannelModel.ListAllEnabled(l.ctx)
	if err != nil {
		return nil, err
	}
	resp := &pay.ListPayChannelsResp{
		List: make([]*pay.PayChannel, 0, len(channels)),
	}
	for _, c := range channels {
		resp.List = append(resp.List, &pay.PayChannel{
			Id:              c.Id,
			Name:            c.Name,
			ChannelCode:     c.ChannelCode,
			ChannelPriority: c.ChannelPriority,
			ChannelIcon:     c.ChannelIcon,
		})
	}
	return resp, nil
}
