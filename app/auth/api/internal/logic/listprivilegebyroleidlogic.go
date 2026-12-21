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

func (l *ListPrivilegeByRoleIdLogic) ListPrivilegeByRoleId(roleId, menuId int64) (resp []types.PrivilegeOptionVO, err error) {
	// 查询角色绑定的权限，再按 menuId 过滤
	list, err := l.svcCtx.PrivilegeModel.FindByRoleId(l.ctx, roleId)
	if err != nil {
		return nil, err
	}
	resp = make([]types.PrivilegeOptionVO, 0, len(list))
	for _, p := range list {
		if p.MenuId.Int64 == menuId {
			resp = append(resp, privilegeToVO(p))
		}
	}
	return resp, nil
}
