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
	Cache       cache.CacheConf
	LearningRpc zrpc.RpcClientConf
	RabbitMQ    mqx.Conf
}
