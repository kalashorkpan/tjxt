// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionIdsByBizIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionIdsByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionIdsByBizIdsLogic {
	return &QueryQuestionIdsByBizIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionIdsByBizIdsLogic) QueryQuestionIdsByBizIds(req *types.IdsReq) (resp []types.QuestionBizDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
