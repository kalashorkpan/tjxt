// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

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
	JwtAuth JwtAuthConf
}

type JwtAuthConf struct {
	PublicKeyPath string
}
