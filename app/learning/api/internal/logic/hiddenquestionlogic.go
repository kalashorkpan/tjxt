// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/errcode"
)

type HiddenQuestionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHiddenQuestionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HiddenQuestionLogic {
	return &HiddenQuestionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// HiddenQuestion 设置问题隐藏状态。
func (l *HiddenQuestionLogic) HiddenQuestion(id int64, hidden bool) error {
	if err := l.svcCtx.InteractionQuestionModel.UpdateHidden(l.ctx, id, hidden); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
