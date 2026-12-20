package authservicelogic

import (
	"context"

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

// 查询角色
func (l *QueryRoleByIdLogic) QueryRoleById(in *auth.QueryRoleByIdReq) (*auth.QueryRoleByIdResp, error) {
	// todo: add your logic here and delete this line

	return &auth.QueryRoleByIdResp{}, nil
}
