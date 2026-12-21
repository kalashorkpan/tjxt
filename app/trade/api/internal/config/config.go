package config

import (
	"tianji/pkg/asynqx"
	"tianji/pkg/dtmx"
	"tianji/pkg/mqx"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Cache        cache.CacheConf
	CourseRpc    zrpc.RpcClientConf
	PayRpc       zrpc.RpcClientConf
	LearningRpc  zrpc.RpcClientConf
	PromotionRpc zrpc.RpcClientConf
	JwtAuth      JwtAuthConf
	Snowflake    SnowflakeConf
	Trade        TradeConf
	Dtm          dtmx.Conf
	Asynq        asynqx.Conf
	RabbitMQ     mqx.Conf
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
	// RefundJobIntervalSeconds 退款定时任务轮询间隔（秒），默认 30
	RefundJobIntervalSeconds int
	// RefundJobBatchSize 每轮退款处理的最大条数，默认 2
	RefundJobBatchSize int
	// MaxCourseAmount 购物车最大课程数量，默认 10
	MaxCourseAmount int
	// OrderTimeoutMinutes 订单未支付超时时间（分钟），默认 30
	OrderTimeoutMinutes int
	// OrderTimeoutBatchSize 每轮超时关闭处理的最大条数，默认 50
	OrderTimeoutBatchSize int
}
