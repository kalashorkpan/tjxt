// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"
)

type BindRoleMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindRoleMenusLogic {
	return &BindRoleMenusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindRoleMenusLogic) BindRoleMenus(roleId int64, menuIds []int64) error {
	// 先删除旧绑定，再写入新绑定（全量覆盖）
	if err := l.svcCtx.RoleMenuModel.DeleteByRole(l.ctx, roleId); err != nil {
		return errcode.ErrDbUpdate
	}
	for _, menuId := range menuIds {
		rm := &model.RoleMenu{
			Id:     snowflake.Next(),
			RoleId: roleId,
			MenuId: menuId,
		}
		if _, err := l.svcCtx.RoleMenuModel.Insert(l.ctx, rm); err != nil {
			return errcode.ErrDbSave
		}
	}
	return nil
}
