// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateNoteLogic {
	return &UpdateNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateNote 更新笔记。
func (l *UpdateNoteLogic) UpdateNote(req *types.NoteFormDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	n, err := l.svcCtx.NoteModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return notFoundErr()
		}
		return err
	}
	n.Content = sql.NullString{String: req.Content, Valid: req.Content != ""}
	if err := l.svcCtx.NoteModel.Update(l.ctx, n); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
