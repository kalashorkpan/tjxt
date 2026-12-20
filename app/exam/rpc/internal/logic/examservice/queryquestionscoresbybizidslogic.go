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

// 查询题目分数
func (l *QueryQuestionScoresByBizIdsLogic) QueryQuestionScoresByBizIds(in *exam.QueryQuestionScoresByBizIdsReq) (*exam.QueryQuestionScoresByBizIdsResp, error) {
	// todo: add your logic here and delete this line

	return &exam.QueryQuestionScoresByBizIdsResp{}, nil
}
