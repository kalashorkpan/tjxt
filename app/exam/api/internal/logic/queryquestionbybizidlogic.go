// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByBizIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByBizIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByBizIdLogic {
	return &QueryQuestionByBizIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionByBizIdLogic) QueryQuestionByBizId() (resp []types.QuestionDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
