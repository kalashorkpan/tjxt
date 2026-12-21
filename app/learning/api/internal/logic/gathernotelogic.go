// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"
)

type GatherNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGatherNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GatherNoteLogic {
	return &GatherNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GatherNote 采集他人笔记（在 note_user 建立引用关系）。
func (l *GatherNoteLogic) GatherNote(noteId int64) error {
	userId := authctx.UserID(l.ctx)
	// 判断是否已采集
	if _, err := l.svcCtx.NoteUserModel.FindByNoteAndUser(l.ctx, noteId, userId); err == nil {
		return errcode.New("笔记已采集")
	}
	nu := &model.NoteUser{
		Id:         snowflake.Next(),
		NoteId:     noteId,
		UserId:     userId,
		IsGathered: 1,
	}
	if _, err := l.svcCtx.NoteUserModel.Insert(l.ctx, nu); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
