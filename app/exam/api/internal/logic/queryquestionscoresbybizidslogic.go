// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionScoresByBizIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionScoresByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionScoresByBizIdsLogic {
	return &QueryQuestionScoresByBizIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionScoresByBizIds 查询业务 id 对应题目分数。
func (l *QueryQuestionScoresByBizIdsLogic) QueryQuestionScoresByBizIds(req *types.IdsReq) (resp *types.ScoreMap, err error) {
	scoreMap, err := l.svcCtx.QuestionBizModel.FindScoresByBizIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]int, len(scoreMap))
	for k, v := range scoreMap {
		m[k] = int(v)
	}
	return &types.ScoreMap{Map: m}, nil
}
