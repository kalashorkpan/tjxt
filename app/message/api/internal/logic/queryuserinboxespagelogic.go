// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserInBoxesPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserInBoxesPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserInBoxesPageLogic {
	return &QueryUserInBoxesPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryUserInBoxesPageLogic) QueryUserInBoxesPage(req *types.UserInboxQuery) (resp *types.UserInboxPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
