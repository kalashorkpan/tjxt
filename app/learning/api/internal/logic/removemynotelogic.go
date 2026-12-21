// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/errcode"
)

type RemoveMyNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveMyNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveMyNoteLogic {
	return &RemoveMyNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RemoveMyNote 删除我的笔记。
func (l *RemoveMyNoteLogic) RemoveMyNote(id int64) error {
	if err := l.svcCtx.NoteModel.Delete(l.ctx, id); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
