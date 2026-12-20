package authservicelogic

import (
	"context"

	"tianji/app/auth/rpc/auth"
	"tianji/app/auth/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAllRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllRolesLogic {
	return &ListAllRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询所有角色
func (l *ListAllRolesLogic) ListAllRoles(in *auth.EmptyReq) (*auth.ListAllRolesResp, error) {
	// todo: add your logic here and delete this line

	return &auth.ListAllRolesResp{}, nil
}
