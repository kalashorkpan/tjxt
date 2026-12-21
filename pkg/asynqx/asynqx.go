// Package asynqx 封装 Asynq 定时任务（对齐 Java XXL-JOB）的公共配置与任务定义。
package asynqx

import (
	"github.com/hibiken/asynq"
)

// 任务类型常量。
const (
	TypeRefundPolling   = "refund:polling"    // 退款轮询（对齐 RefundJobHandler）
	TypeOrderTimeout    = "order:timeout"     // 订单超时关闭（对齐 OrderTimeoutJob）
	TypeCouponExpire    = "coupon:expire"     // 优惠券过期处理
	TypeBoardSnapshot   = "board:snapshot"    // 看板数据快照统计
)

// Conf Asynq Redis 连接与调度配置。
type Conf struct {
	Addr     string
	Password string
	DB       int
	// Concurrency worker 并发数，默认 4
	Concurrency int
}

// RedisOpt 将配置转换为 Asynq 的 RedisConnOpt。
func (c Conf) RedisOpt() asynq.RedisConnOpt {
	return &asynq.RedisClientOpt{
		Addr:     c.Addr,
		Password: c.Password,
		DB:       c.DB,
	}
}

// NewTask 创建一个无 payload 的定时触发任务。
func NewTask(typename string) *asynq.Task {
	return asynq.NewTask(typename, nil)
}
