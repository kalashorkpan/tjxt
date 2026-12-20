package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByIdsLogic {
	return &QueryQuestionByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据id集合查询题目
func (l *QueryQuestionByIdsLogic) QueryQuestionByIds(in *exam.QueryQuestionByIdsReq) (*exam.QueryQuestionByIdsResp, error) {
	// todo: add your logic here and delete this line

	return &exam.QueryQuestionByIdsResp{}, nil
}
