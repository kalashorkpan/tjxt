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

func (l *QueryQuestionByIdsLogic) QueryQuestionByIds(req *types.IdsReq) (resp []types.QuestionDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
