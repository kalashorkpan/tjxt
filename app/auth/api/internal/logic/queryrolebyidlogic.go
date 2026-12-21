// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/app/auth/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRoleByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRoleByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRoleByIdLogic {
	return &QueryRoleByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryRoleByIdLogic) QueryRoleById(id int64) (resp *types.RoleDTO, err error) {
	role, err := l.svcCtx.RoleModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	dto := roleToDTO(role)
	return &dto, nil
}
