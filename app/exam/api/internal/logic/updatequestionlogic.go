// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"
	"tianji/app/exam/model"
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

// UpdateQuestion 更新题目。
func (l *UpdateQuestionLogic) UpdateQuestion(idStr string, req *types.QuestionFormDTO) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	q, err := l.svcCtx.QuestionModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("题目不存在")
		}
		return err
	}
	q.Name = req.Title
	q.Type = int64(req.Type)
	q.Score = int64(req.Score)
	if req.SubjectId > 0 {
		q.CateId1 = req.SubjectId
	}
	if err := l.svcCtx.QuestionModel.Update(l.ctx, q); err != nil {
		return errcode.ErrDbUpdate
	}
	// 更新详情（若存在）
	if detail, err := l.svcCtx.QuestionDetailModel.FindOne(l.ctx, id); err == nil {
		detail.Answer = req.Answer
		detail.Analysis = req.Content
		if err := l.svcCtx.QuestionDetailModel.Update(l.ctx, detail); err != nil {
			return errcode.ErrDbUpdate
		}
	}
	return nil
}
