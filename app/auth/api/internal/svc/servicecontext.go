package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/auth/api/internal/config"
	"tianji/app/auth/model"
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

	// RBAC 相关 model
	MenuModel         model.MenuModel
	PrivilegeModel    model.PrivilegeModel
	RoleModel         model.RoleModel
	RoleMenuModel     model.RoleMenuModel
	RolePrivilegeModel model.RolePrivilegeModel
	AccountRoleModel  model.AccountRoleModel
	LoginRecordModel  model.LoginRecordModel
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

	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:             c,
		TokenManager:       jwt.NewTokenManager(publicKey, privateKey),
		PublicKeyBase64:    pubBase64,
		UserRpc:            userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
		MenuModel:          model.NewMenuModel(conn, c.Cache),
		PrivilegeModel:     model.NewPrivilegeModel(conn, c.Cache),
		RoleModel:          model.NewRoleModel(conn, c.Cache),
		RoleMenuModel:      model.NewRoleMenuModel(conn, c.Cache),
		RolePrivilegeModel: model.NewRolePrivilegeModel(conn, c.Cache),
		AccountRoleModel:   model.NewAccountRoleModel(conn, c.Cache),
		LoginRecordModel:   model.NewLoginRecordModel(conn, c.Cache),
	}
}
