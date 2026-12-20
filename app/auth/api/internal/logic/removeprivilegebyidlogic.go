// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
)

type RemovePrivilegeByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemovePrivilegeByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemovePrivilegeByIdLogic {
	return &RemovePrivilegeByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemovePrivilegeByIdLogic) RemovePrivilegeById() error {
	// todo: add your logic here and delete this line

	return nil
}
