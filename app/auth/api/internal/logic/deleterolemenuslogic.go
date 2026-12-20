// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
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

func (l *DeleteRoleMenusLogic) DeleteRoleMenus() error {
	// todo: add your logic here and delete this line

	return nil
}
