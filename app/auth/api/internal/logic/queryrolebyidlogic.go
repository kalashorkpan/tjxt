// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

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

func (l *QueryRoleByIdLogic) QueryRoleById() (resp *types.RoleDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
