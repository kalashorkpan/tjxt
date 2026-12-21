// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByIdsLogic {
	return &QueryQuestionByIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionByIds 根据 id 集合查询题目。
func (l *QueryQuestionByIdsLogic) QueryQuestionByIds(req *types.IdsReq) (resp []types.QuestionDTO, err error) {
	questions, err := l.svcCtx.QuestionModel.FindByIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	resp = make([]types.QuestionDTO, 0, len(questions))
	for _, q := range questions {
		resp = append(resp, types.QuestionDTO{
			Id:    q.Id,
			Score: int(q.Score),
		})
	}
	return resp, nil
}
