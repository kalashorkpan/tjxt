// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/promotion/api/internal/svc"
)

type PauseIssueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPauseIssueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PauseIssueLogic {
	return &PauseIssueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PauseIssueLogic) PauseIssue() error {
	// todo: add your logic here and delete this line

	return nil
}
