// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"
	"tianji/app/pay/model"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddPayChannelLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddPayChannelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddPayChannelLogic {
	return &AddPayChannelLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddPayChannel 新增支付渠道。
func (l *AddPayChannelLogic) AddPayChannel(req *types.PayChannelDTO) (resp int64, err error) {
	ch := &model.PayChannel{
		Id:          snowflake.Next(),
		Name:        req.Name,
		ChannelCode: req.Code,
		Status:      1, // 默认使用中
	}
	if _, err := l.svcCtx.PayChannelModel.Insert(l.ctx, ch); err != nil {
		return 0, err
	}
	return ch.Id, nil
}
