// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionPageLogic {
	return &QueryQuestionPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionPageLogic) QueryQuestionPage(req *types.QuestionPageQuery) (resp *types.QuestionPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
