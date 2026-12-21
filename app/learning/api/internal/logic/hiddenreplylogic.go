// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/errcode"
)

type HiddenReplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHiddenReplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HiddenReplyLogic {
	return &HiddenReplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// HiddenReply 设置回答隐藏状态。
func (l *HiddenReplyLogic) HiddenReply(id int64, hidden bool) error {
	if err := l.svcCtx.InteractionReplyModel.UpdateHidden(l.ctx, id, hidden); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
