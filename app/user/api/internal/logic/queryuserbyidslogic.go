// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdsLogic {
	return &QueryUserByIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryUserByIdsLogic) QueryUserByIds(req *types.IdsReq) (resp []types.UserDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
