// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
)

type DeleteRolePrivilegesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteRolePrivilegesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRolePrivilegesLogic {
	return &DeleteRolePrivilegesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteRolePrivilegesLogic) DeleteRolePrivileges() error {
	// todo: add your logic here and delete this line

	return nil
}
