// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListStaffRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListStaffRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListStaffRolesLogic {
	return &ListStaffRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListStaffRolesLogic) ListStaffRoles() (resp []types.RoleDTO, err error) {
	list, err := l.svcCtx.RoleModel.ListAll(l.ctx)
	if err != nil {
		return nil, err
	}
	return roleToDTOs(list), nil
}
