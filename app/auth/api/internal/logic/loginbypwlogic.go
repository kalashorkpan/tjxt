// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginByPwLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginByPwLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginByPwLogic {
	return &LoginByPwLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginByPwLogic) LoginByPw(req *types.LoginFormDTO) (resp string, err error) {
	// todo: add your logic here and delete this line

	return
}
