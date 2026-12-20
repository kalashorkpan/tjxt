// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/exam/api/internal/svc"
)

type CheckNameValidLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckNameValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckNameValidLogic {
	return &CheckNameValidLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckNameValidLogic) CheckNameValid() (resp bool, err error) {
	// todo: add your logic here and delete this line

	return
}
