package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Cache   cache.CacheConf
	UserRpc zrpc.RpcClientConf
	// JwtAuth JWT 密钥配置（RSA 非对称）
	JwtAuth JwtAuthConf
}

type JwtAuthConf struct {
	// PrivateKeyPath RSA 私钥文件路径（PEM），签发 token 用
	PrivateKeyPath string
	// PublicKeyPath RSA 公钥文件路径（PEM），通过 /jwks 暴露
	PublicKeyPath string
	// AccessExpire access-token 有效期（秒），对齐 Java JWT_TOKEN_TTL
	AccessExpire int64
	// RefreshExpire refresh-token 有效期（秒）
	RefreshExpire int64
}
