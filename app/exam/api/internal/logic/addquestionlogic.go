// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"
	"tianji/app/exam/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddQuestionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddQuestionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddQuestionLogic {
	return &AddQuestionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddQuestion 新增题目（题干 + 详情）。
func (l *AddQuestionLogic) AddQuestion(req *types.QuestionFormDTO) error {
	id := snowflake.Next()
	q := &model.Question{
		Id:      id,
		Name:    req.Title,
		Type:    int64(req.Type),
		Score:   int64(req.Score),
		CateId1: req.SubjectId,
		Creater: 0,
		Updater: 0,
	}
	if _, err := l.svcCtx.QuestionModel.Insert(l.ctx, q); err != nil {
		return errcode.ErrDbSave
	}
	// 题干详情（answer/content）
	detail := &model.QuestionDetail{
		Id:       id,
		Answer:   req.Answer,
		Analysis: req.Content,
		Options:  sql.NullString{},
	}
	if _, err := l.svcCtx.QuestionDetailModel.Insert(l.ctx, detail); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
