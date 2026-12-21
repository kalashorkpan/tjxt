// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminLoginByPwLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminLoginByPwLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminLoginByPwLogic {
	return &AdminLoginByPwLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AdminLoginByPw 管理端登录，对齐 Java AccountServiceImpl.login（isStaff=true）。
func (l *AdminLoginByPwLogic) AdminLoginByPw(req *types.LoginFormDTO) (resp string, err error) {
	loginLogic := &LoginByPwLogic{
		Logger: l.Logger,
		ctx:    l.ctx,
		svcCtx: l.svcCtx,
	}
	return loginLogic.login(req, true)
}
