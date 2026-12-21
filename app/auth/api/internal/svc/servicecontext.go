package svc

import (
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/auth/api/internal/config"
	"tianji/app/user/rpc/userservice"
	"tianji/pkg/jwt"
)

type ServiceContext struct {
	Config       config.Config
	TokenManager *jwt.TokenManager
	// PublicKeyBase64 预生成的 X.509 Base64 公钥，供 /jwks 直接返回
	PublicKeyBase64 string
	// UserRpc user 服务 RPC 客户端（登录时查用户详情）
	UserRpc userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 加载 RSA 公私钥
	publicKey, err := jwt.LoadPublicKey(c.JwtAuth.PublicKeyPath)
	if err != nil {
		panic("load jwt public key failed: " + err.Error())
	}
	privateKey, err := jwt.LoadPrivateKey(c.JwtAuth.PrivateKeyPath)
	if err != nil {
		panic("load jwt private key failed: " + err.Error())
	}

	// 预生成 Base64 公钥
	pubBase64, err := jwt.PublicKeyToBase64(publicKey)
	if err != nil {
		panic("encode jwt public key failed: " + err.Error())
	}

	return &ServiceContext{
		Config:          c,
		TokenManager:    jwt.NewTokenManager(publicKey, privateKey),
		PublicKeyBase64: pubBase64,
		UserRpc:         userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
	}
}
