// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllPrivilegesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAllPrivilegesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllPrivilegesLogic {
	return &ListAllPrivilegesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAllPrivilegesLogic) ListAllPrivileges(req *types.PageQuery) (resp *types.PrivilegePageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
