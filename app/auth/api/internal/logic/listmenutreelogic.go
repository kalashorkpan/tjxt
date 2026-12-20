// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMenuTreeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListMenuTreeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMenuTreeLogic {
	return &ListMenuTreeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListMenuTreeLogic) ListMenuTree() (resp []types.MenuOptionVO, err error) {
	// todo: add your logic here and delete this line

	return
}
