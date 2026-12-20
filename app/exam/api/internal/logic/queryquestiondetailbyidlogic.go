// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionDetailByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionDetailByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionDetailByIdLogic {
	return &QueryQuestionDetailByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionDetailByIdLogic) QueryQuestionDetailById() (resp *types.QuestionDetailVO, err error) {
	// todo: add your logic here and delete this line

	return
}
