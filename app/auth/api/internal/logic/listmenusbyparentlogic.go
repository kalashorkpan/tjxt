// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMenusByParentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListMenusByParentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMenusByParentLogic {
	return &ListMenusByParentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListMenusByParentLogic) ListMenusByParent(pid int64) (resp []types.MenuOptionVO, err error) {
	menus, err := l.svcCtx.MenuModel.FindByParent(l.ctx, pid)
	if err != nil {
		return nil, err
	}
	return menuToVOs(menus), nil
}
