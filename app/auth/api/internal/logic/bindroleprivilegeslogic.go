// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
)

type BindRolePrivilegesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindRolePrivilegesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindRolePrivilegesLogic {
	return &BindRolePrivilegesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindRolePrivilegesLogic) BindRolePrivileges() error {
	// todo: add your logic here and delete this line

	return nil
}
