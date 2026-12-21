// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByPageLogic {
	return &QueryQuestionByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionByPage 分页查询题目。
func (l *QueryQuestionByPageLogic) QueryQuestionByPage(req *types.QuestionPageQuery) (resp *types.QuestionPageDTO, err error) {
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	questions, err := l.svcCtx.QuestionModel.FindByPage(l.ctx, req.Keyword, req.SubjectId, offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.QuestionModel.CountByCondition(l.ctx, req.Keyword, req.SubjectId)
	if err != nil {
		return nil, err
	}

	list := make([]types.QuestionPageVO, 0, len(questions))
	for _, q := range questions {
		list = append(list, types.QuestionPageVO{
			Id:    q.Id,
			Title: q.Name,
			Type:  int(q.Type),
		})
	}
	pages := (total + limit - 1) / limit
	return &types.QuestionPageDTO{
		Total: total,
		Pages: pages,
		List:  list,
	}, nil
}
