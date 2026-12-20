package userservicelogic

import (
	"context"

	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdsLogic {
	return &QueryUserByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 批量查询用户信息
func (l *QueryUserByIdsLogic) QueryUserByIds(in *user.QueryUserByIdsReq) (*user.QueryUserByIdsResp, error) {
	// todo: add your logic here and delete this line

	return &user.QueryUserByIdsResp{}, nil
}
