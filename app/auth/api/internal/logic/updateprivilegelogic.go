// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePrivilegeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePrivilegeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePrivilegeLogic {
	return &UpdatePrivilegeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePrivilegeLogic) UpdatePrivilege(req *types.PrivilegeDTO) (resp *types.PrivilegeDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
