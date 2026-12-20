// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/user/api/internal/svc"
)

type QueryUserTypeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserTypeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserTypeLogic {
	return &QueryUserTypeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryUserTypeLogic) QueryUserType() (resp int, err error) {
	// todo: add your logic here and delete this line

	return
}
