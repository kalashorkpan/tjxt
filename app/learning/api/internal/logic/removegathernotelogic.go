// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
)

type RemoveGatherNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveGatherNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveGatherNoteLogic {
	return &RemoveGatherNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RemoveGatherNote 取消采集笔记。
func (l *RemoveGatherNoteLogic) RemoveGatherNote(noteId int64) error {
	if err := l.svcCtx.NoteUserModel.DeleteByNoteAndUser(l.ctx, noteId, authctx.UserID(l.ctx)); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
