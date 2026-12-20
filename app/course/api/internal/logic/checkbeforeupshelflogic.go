// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/course/api/internal/svc"
)

type CheckBeforeUpShelfLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckBeforeUpShelfLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckBeforeUpShelfLogic {
	return &CheckBeforeUpShelfLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckBeforeUpShelfLogic) CheckBeforeUpShelf() error {
	// todo: add your logic here and delete this line

	return nil
}
