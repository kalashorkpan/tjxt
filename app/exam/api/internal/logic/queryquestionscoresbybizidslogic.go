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

func (l *QueryQuestionScoresByBizIdsLogic) QueryQuestionScoresByBizIds(req *types.IdsReq) (resp *types.ScoreMap, err error) {
	// todo: add your logic here and delete this line

	return
}
