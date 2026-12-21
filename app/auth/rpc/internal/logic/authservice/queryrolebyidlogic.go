package authservicelogic

import (
	"context"

	"tianji/app/auth/model"
	"tianji/app/auth/rpc/auth"
	"tianji/app/auth/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRoleByIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryRoleByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRoleByIdLogic {
	return &QueryRoleByIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询角色（对齐 Java RoleServiceImpl.queryRoleById）。
func (l *QueryRoleByIdLogic) QueryRoleById(in *auth.QueryRoleByIdReq) (*auth.QueryRoleByIdResp, error) {
	role, err := l.svcCtx.RoleModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		if err == model.ErrNotFound {
			return &auth.QueryRoleByIdResp{}, nil
		}
		return nil, err
	}
	return &auth.QueryRoleByIdResp{Role: &auth.RoleDTO{
		Id:   role.Id,
		Name: role.Name,
		Code: role.Code,
	}}, nil
}
