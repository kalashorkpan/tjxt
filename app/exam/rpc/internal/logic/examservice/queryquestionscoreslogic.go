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

// 查询题目分数
func (l *QueryQuestionScoresLogic) QueryQuestionScores(in *exam.QueryQuestionScoresReq) (*exam.QueryQuestionScoresResp, error) {
	// todo: add your logic here and delete this line

	return &exam.QueryQuestionScoresResp{}, nil
}
