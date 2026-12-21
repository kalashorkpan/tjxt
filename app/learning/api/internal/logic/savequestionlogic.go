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

type SaveQuestionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveQuestionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveQuestionLogic {
	return &SaveQuestionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SaveQuestion 新增互动问题。
func (l *SaveQuestionLogic) SaveQuestion(req *types.QuestionFormDTO) error {
	q := &model.InteractionQuestion{
		Id:          snowflake.Next(),
		Title:       req.Title,
		Description: sql.NullString{String: req.Content, Valid: req.Content != ""},
		CourseId:    req.CourseId,
		UserId:      authctx.UserID(l.ctx),
		Anonymity:   boolToInt64(req.Anonymous),
	}
	if req.SectionId != 0 {
		q.SectionId = sqlNullInt64(req.SectionId)
	}
	if _, err := l.svcCtx.InteractionQuestionModel.Insert(l.ctx, q); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
