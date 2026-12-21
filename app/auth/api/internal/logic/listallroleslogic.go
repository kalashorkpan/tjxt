// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAllRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllRolesLogic {
	return &ListAllRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAllRolesLogic) ListAllRoles() (resp []types.RoleDTO, err error) {
	list, err := l.svcCtx.RoleModel.ListAll(l.ctx)
	if err != nil {
		return nil, err
	}
	return roleToDTOs(list), nil
}
