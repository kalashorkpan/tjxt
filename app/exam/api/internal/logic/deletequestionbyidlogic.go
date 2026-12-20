// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/exam/api/internal/svc"
)

type DeleteQuestionByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteQuestionByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteQuestionByIdLogic {
	return &DeleteQuestionByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteQuestionByIdLogic) DeleteQuestionById() error {
	// todo: add your logic here and delete this line

	return nil
}
