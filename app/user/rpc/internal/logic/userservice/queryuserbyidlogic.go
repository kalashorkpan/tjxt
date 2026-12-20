package userservicelogic

import (
	"context"

	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdLogic {
	return &QueryUserByIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据id查询单个用户信息
func (l *QueryUserByIdLogic) QueryUserById(in *user.QueryUserByIdReq) (*user.QueryUserByIdResp, error) {
	// todo: add your logic here and delete this line

	return &user.QueryUserByIdResp{}, nil
}
