// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
	"tianji/pkg/errcode"
)

type DeleteRoleMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRoleMenusLogic {
	return &DeleteRoleMenusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteRoleMenusLogic) DeleteRoleMenus(roleId int64) error {
	if err := l.svcCtx.RoleMenuModel.DeleteByRole(l.ctx, roleId); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
