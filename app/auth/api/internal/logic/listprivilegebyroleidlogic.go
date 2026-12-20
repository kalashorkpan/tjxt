// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPrivilegeByRoleIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPrivilegeByRoleIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPrivilegeByRoleIdLogic {
	return &ListPrivilegeByRoleIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListPrivilegeByRoleIdLogic) ListPrivilegeByRoleId() (resp []types.PrivilegeOptionVO, err error) {
	// todo: add your logic here and delete this line

	return
}
