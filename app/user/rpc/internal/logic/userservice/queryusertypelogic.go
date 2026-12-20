package userservicelogic

import (
	"context"

	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserTypeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserTypeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserTypeLogic {
	return &QueryUserTypeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询用户类型
func (l *QueryUserTypeLogic) QueryUserType(in *user.QueryUserTypeReq) (*user.QueryUserTypeResp, error) {
	// todo: add your logic here and delete this line

	return &user.QueryUserTypeResp{}, nil
}
