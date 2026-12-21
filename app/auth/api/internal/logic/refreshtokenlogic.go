// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
	"tianji/pkg/errcode"
)

type RefreshTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefreshTokenLogic) RefreshToken(token string) (resp string, err error) {
	if token == "" {
		return "", errcode.ErrInvalidToken
	}
	// 解析旧 token（refresh 时允许已过期，这里用 ParseToken 校验签名）
	user, err := l.svcCtx.TokenManager.ParseToken(token)
	if err != nil {
		return "", errcode.ErrInvalidToken
	}
	accessExpire := l.svcCtx.Config.JwtAuth.AccessExpire
	if accessExpire <= 0 {
		accessExpire = 300
	}
	newToken, err := l.svcCtx.TokenManager.GenerateToken(*user, time.Duration(accessExpire)*time.Second)
	if err != nil {
		return "", err
	}
	return newToken, nil
}
