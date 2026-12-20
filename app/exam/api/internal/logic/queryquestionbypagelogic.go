// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByPageLogic {
	return &QueryQuestionByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionByPageLogic) QueryQuestionByPage(req *types.QuestionPageQuery) (resp *types.QuestionPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
