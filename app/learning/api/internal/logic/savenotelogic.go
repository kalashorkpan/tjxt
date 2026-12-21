// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveNoteLogic {
	return &SaveNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SaveNote 新增笔记。
func (l *SaveNoteLogic) SaveNote(req *types.NoteFormDTO) error {
	n := &model.Note{
		Id:        snowflake.Next(),
		UserId:    authctx.UserID(l.ctx),
		CourseId:  req.CourseId,
		Content:   sql.NullString{String: req.Content, Valid: req.Content != ""},
		AuthorId:  sql.NullInt64{Int64: authctx.UserID(l.ctx), Valid: true},
	}
	if req.SectionId != 0 {
		n.SectionId = sqlNullInt64(req.SectionId)
	}
	if _, err := l.svcCtx.NoteModel.Insert(l.ctx, n); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
