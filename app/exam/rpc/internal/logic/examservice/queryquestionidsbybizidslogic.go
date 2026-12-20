package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionIdsByBizIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionIdsByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionIdsByBizIdsLogic {
	return &QueryQuestionIdsByBizIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据业务id集合查询题目
func (l *QueryQuestionIdsByBizIdsLogic) QueryQuestionIdsByBizIds(in *exam.QueryQuestionIdsByBizIdsReq) (*exam.QueryQuestionIdsByBizIdsResp, error) {
	// todo: add your logic here and delete this line

	return &exam.QueryQuestionIdsByBizIdsResp{}, nil
}
