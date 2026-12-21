// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMenuTreeByUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListMenuTreeByUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMenuTreeByUserLogic {
	return &ListMenuTreeByUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListMenuTreeByUserLogic) ListMenuTreeByUser() (resp []types.MenuOptionVO, err error) {
	// 取当前登录用户的角色 id
	roleId := authctx.RoleID(l.ctx)
	if roleId == 0 {
		// 兼容：部分场景仅注入了 userId，则通过 account_role 查角色
		userId := authctx.UserID(l.ctx)
		if userId == 0 {
			return []types.MenuOptionVO{}, nil
		}
		roleIds, e := l.svcCtx.AccountRoleModel.FindRoleIdsByAccount(l.ctx, userId)
		if e != nil {
			return nil, e
		}
		if len(roleIds) == 0 {
			return []types.MenuOptionVO{}, nil
		}
		roleId = roleIds[0]
	}

	menus, err := l.svcCtx.MenuModel.FindByRoleId(l.ctx, roleId)
	if err != nil {
		return nil, err
	}
	return menuToVOs(menus), nil
}
