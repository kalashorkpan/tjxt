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
	Cache     cache.CacheConf
	CourseRpc zrpc.RpcClientConf
	PayRpc    zrpc.RpcClientConf
	JwtAuth   JwtAuthConf
	Snowflake SnowflakeConf
	Trade     TradeConf
}

type JwtAuthConf struct {
	PublicKeyPath string
}

type SnowflakeConf struct {
	Node int64
}

// TradeConf 交易配置（对齐 Java TradeProperties）
type TradeConf struct {
	// PayOrderTTLMinutes 支付订单超时时间（分钟）
	PayOrderTTLMinutes int
}
