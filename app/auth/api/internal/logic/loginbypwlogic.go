// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"errors"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/app/user/rpc/userservice"
	"tianji/pkg/jwt"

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

// LoginByPw 登录并签发 token，对齐 Java AccountServiceImpl.login（isStaff=false）。
// 流程：调 user 服务校验用户 → 签发 RS256 token → 返回 token 字符串。
func (l *LoginByPwLogic) LoginByPw(req *types.LoginFormDTO) (resp string, err error) {
	return l.login(req, false)
}

func (l *LoginByPwLogic) login(req *types.LoginFormDTO, isStaff bool) (string, error) {
	// 1. 调 user 服务查询并校验用户
	detail, err := l.svcCtx.UserRpc.QueryUserDetail(l.ctx, &userservice.QueryUserDetailReq{
		CellPhone: req.CellPhone,
		Password:  req.Password,
		Username:  req.Username,
		IsStaff:   isStaff,
		LoginType: int32(req.Type),
	})
	if err != nil {
		return "", errors.New("登录信息有误")
	}
	if detail == nil || detail.UserId == 0 {
		return "", errors.New("登录信息有误")
	}

	// 2. 签发 token
	accessExpire := l.svcCtx.Config.JwtAuth.AccessExpire
	if accessExpire <= 0 {
		accessExpire = 300
	}
	token, err := l.svcCtx.TokenManager.GenerateToken(jwt.LoginUser{
		UserId:     detail.UserId,
		RoleId:     detail.RoleId,
		RememberMe: req.RememberMe,
	}, time.Duration(accessExpire)*time.Second)
	if err != nil {
		return "", err
	}

	return token, nil
}
