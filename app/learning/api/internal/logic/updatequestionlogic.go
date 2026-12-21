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

type UpdateQuestionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateQuestionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateQuestionLogic {
	return &UpdateQuestionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateQuestion 更新互动问题。
func (l *UpdateQuestionLogic) UpdateQuestion(req *types.QuestionFormDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	q, err := l.svcCtx.InteractionQuestionModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return notFoundErr()
		}
		return err
	}
	q.Title = req.Title
	q.Description = sql.NullString{String: req.Content, Valid: req.Content != ""}
	if req.SectionId != 0 {
		q.SectionId = sqlNullInt64(req.SectionId)
	}
	if err := l.svcCtx.InteractionQuestionModel.Update(l.ctx, q); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
