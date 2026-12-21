package config

import (
	"tianji/pkg/dtmx"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Cache     cache.CacheConf
	TradeRpc  zrpc.RpcClientConf
	Snowflake SnowflakeConf
	JwtAuth   JwtAuthConf
	Dtm       dtmx.Conf
}

type SnowflakeConf struct {
	Node int64
}

type JwtAuthConf struct {
	PublicKeyPath string
}
