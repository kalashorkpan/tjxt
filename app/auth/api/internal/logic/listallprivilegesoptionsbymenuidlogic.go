// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllPrivilegesOptionsByMenuIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAllPrivilegesOptionsByMenuIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllPrivilegesOptionsByMenuIdLogic {
	return &ListAllPrivilegesOptionsByMenuIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAllPrivilegesOptionsByMenuIdLogic) ListAllPrivilegesOptionsByMenuId(menuId int64) (resp []types.PrivilegeOptionVO, err error) {
	list, err := l.svcCtx.PrivilegeModel.FindByMenuId(l.ctx, menuId)
	if err != nil {
		return nil, err
	}
	return privilegeToVOs(list), nil
}
