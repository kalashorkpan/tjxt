// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/errcode"
)

type HiddenNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHiddenNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HiddenNoteLogic {
	return &HiddenNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// HiddenNote 设置笔记隐藏状态。
func (l *HiddenNoteLogic) HiddenNote(id int64, hidden bool) error {
	if err := l.svcCtx.NoteModel.UpdateHidden(l.ctx, id, hidden); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
