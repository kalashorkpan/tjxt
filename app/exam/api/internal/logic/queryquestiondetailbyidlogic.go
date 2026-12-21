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

type QueryQuestionDetailByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionDetailByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionDetailByIdLogic {
	return &QueryQuestionDetailByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionDetailById 查询题目详情。
func (l *QueryQuestionDetailByIdLogic) QueryQuestionDetailById(idStr string) (resp *types.QuestionDetailVO, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	q, err := l.svcCtx.QuestionModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("题目不存在")
		}
		return nil, err
	}
	resp = &types.QuestionDetailVO{
		Id:    q.Id,
		Title: q.Name,
		Type:  int(q.Type),
	}
	// 查询详情（answer/content）
	if detail, err := l.svcCtx.QuestionDetailModel.FindOne(l.ctx, id); err == nil {
		resp.Answer = detail.Answer
		resp.Content = detail.Analysis
	}
	return resp, nil
}
