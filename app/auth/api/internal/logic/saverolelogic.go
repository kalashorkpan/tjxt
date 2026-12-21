// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveRoleLogic {
	return &SaveRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveRoleLogic) SaveRole(req *types.RoleDTO) (resp *types.RoleDTO, err error) {
	now := time.Now()
	r := &model.Role{
		Id:         snowflake.Next(),
		Code:       req.Code,
		Name:       req.Name,
		Type:       1, // 自定义角色
		CreateTime: now,
		UpdateTime: now,
		Deleted:    0,
	}
	if _, err := l.svcCtx.RoleModel.Insert(l.ctx, r); err != nil {
		return nil, errcode.ErrDbSave
	}
	dto := roleToDTO(r)
	return &dto, nil
}
