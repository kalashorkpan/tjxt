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

// 查询所有角色（对齐 Java RoleServiceImpl.listAllRoles）。
func (l *ListAllRolesLogic) ListAllRoles(in *auth.EmptyReq) (*auth.ListAllRolesResp, error) {
	roles, err := l.svcCtx.RoleModel.ListAll(l.ctx)
	if err != nil {
		return nil, err
	}
	list := make([]*auth.RoleDTO, 0, len(roles))
	for _, r := range roles {
		list = append(list, &auth.RoleDTO{Id: r.Id, Name: r.Name, Code: r.Code})
	}
	return &auth.ListAllRolesResp{Roles: list}, nil
}
