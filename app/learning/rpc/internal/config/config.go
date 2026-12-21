package config

import (
	"tianji/pkg/mqx"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		DataSource string
	}
	Cache     cache.CacheConf
	CourseRpc zrpc.RpcClientConf
	Snowflake SnowflakeConf
	RabbitMQ  mqx.Conf
}

type SnowflakeConf struct {
	Node int64
}
