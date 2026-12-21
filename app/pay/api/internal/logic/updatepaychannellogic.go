// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"
	"tianji/app/pay/model"
	"tianji/pkg/errcode"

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

// UpdatePayChannel 更新支付渠道。
func (l *UpdatePayChannelLogic) UpdatePayChannel(idStr string, req *types.PayChannelDTO) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	ch, err := l.svcCtx.PayChannelModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("支付渠道不存在")
		}
		return err
	}
	ch.Name = req.Name
	ch.ChannelCode = req.Code
	return l.svcCtx.PayChannelModel.Update(l.ctx, ch)
}
