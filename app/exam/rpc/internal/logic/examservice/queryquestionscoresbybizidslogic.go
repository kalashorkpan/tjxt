package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionScoresByBizIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionScoresByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionScoresByBizIdsLogic {
	return &QueryQuestionScoresByBizIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询题目分数（对齐 Java QuestionBizServiceImpl.queryQuestionScoresByBizIds）。
func (l *QueryQuestionScoresByBizIdsLogic) QueryQuestionScoresByBizIds(in *exam.QueryQuestionScoresByBizIdsReq) (*exam.QueryQuestionScoresByBizIdsResp, error) {
	scores, err := l.svcCtx.QuestionBizModel.FindScoresByBizIds(l.ctx, in.GetBizIds())
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(scores))
	for id, s := range scores {
		resp[id] = int32(s)
	}
	return &exam.QueryQuestionScoresByBizIdsResp{Scores: resp}, nil
}
