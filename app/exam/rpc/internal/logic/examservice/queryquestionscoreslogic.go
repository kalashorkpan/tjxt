package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionScoresLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionScoresLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionScoresLogic {
	return &QueryQuestionScoresLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询题目分数（对齐 Java QuestionServiceImpl.queryQuestionScores）。
func (l *QueryQuestionScoresLogic) QueryQuestionScores(in *exam.QueryQuestionScoresReq) (*exam.QueryQuestionScoresResp, error) {
	scores, err := l.svcCtx.QuestionModel.FindScoresByIds(l.ctx, in.GetIds())
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(scores))
	for id, s := range scores {
		resp[id] = int32(s)
	}
	return &exam.QueryQuestionScoresResp{Scores: resp}, nil
}
