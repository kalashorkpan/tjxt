// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
)

type GetJwkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetJwkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetJwkLogic {
	return &GetJwkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetJwk 返回 Base64 X.509 公钥，对齐 Java JwkController.getJwk。
// 各业务服务通过此接口动态获取公钥用于验签。
func (l *GetJwkLogic) GetJwk() (string, error) {
	return l.svcCtx.PublicKeyBase64, nil
}
