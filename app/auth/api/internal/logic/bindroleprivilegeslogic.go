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

func (l *BindRolePrivilegesLogic) BindRolePrivileges(roleId int64, privilegeIds []int64) error {
	// 先删除旧绑定，再写入新绑定（全量覆盖）
	if err := l.svcCtx.RolePrivilegeModel.DeleteByRole(l.ctx, roleId); err != nil {
		return errcode.ErrDbUpdate
	}
	for _, privilegeId := range privilegeIds {
		rp := &model.RolePrivilege{
			Id:          snowflake.Next(),
			RoleId:      roleId,
			PrivilegeId: privilegeId,
		}
		if _, err := l.svcCtx.RolePrivilegeModel.Insert(l.ctx, rp); err != nil {
			return errcode.ErrDbSave
		}
	}
	return nil
}
