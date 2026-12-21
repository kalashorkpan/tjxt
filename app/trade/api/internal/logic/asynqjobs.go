package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/asynqx"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

// EnqueueOrderTimeout 投递一轮订单超时关闭任务（自调度续跑用）。
func EnqueueOrderTimeout(ctx context.Context, svcCtx *svc.ServiceContext) {
	if svcCtx.AsynqClient == nil {
		return
	}
	if _, err := svcCtx.AsynqClient.Enqueue(asynqx.NewTask(asynqx.TypeOrderTimeout)); err != nil {
		logx.WithContext(ctx).Errorf("投递订单超时任务失败: %v", err)
	}
}

// StartAsynqWorkers 启动 Asynq 定时任务调度器与 worker。
// scheduler 按 cron 周期投递任务，server 消费执行。
func StartAsynqWorkers(svcCtx *svc.ServiceContext) {
	redisOpt := svcCtx.Config.Asynq.RedisOpt()

	// 1.Scheduler：周期投递
	scheduler := asynq.NewScheduler(redisOpt, nil)
	refundCron := "@every " + itoaDefault(svcCtx.Config.Trade.RefundJobIntervalSeconds, 30) + "s"
	_, _ = scheduler.Register(refundCron, asynqx.NewTask(asynqx.TypeRefundPolling))
	_, _ = scheduler.Register("@every 60s", asynqx.NewTask(asynqx.TypeOrderTimeout))
	go func() {
		if err := scheduler.Run(); err != nil {
			logx.Errorf("Asynq scheduler 停止: %v", err)
		}
	}()

	// 2.Server：消费任务
	mux := asynq.NewServeMux()
	mux.HandleFunc(asynqx.TypeRefundPolling, func(ctx context.Context, t *asynq.Task) error {
		batchSize := svcCtx.Config.Trade.RefundJobBatchSize
		if batchSize <= 0 {
			batchSize = 2
		}
		return ProcessAgreedRefunds(ctx, svcCtx, batchSize)
	})
	mux.HandleFunc(asynqx.TypeOrderTimeout, func(ctx context.Context, t *asynq.Task) error {
		return ProcessOrderTimeout(ctx, svcCtx)
	})

	concurrency := svcCtx.Config.Asynq.Concurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: concurrency})
	go func() {
		if err := srv.Run(mux); err != nil {
			logx.Errorf("Asynq server 停止: %v", err)
		}
	}()
	logx.Infof("Asynq 定时任务已启动（refund=%s, orderTimeout=@every 60s）", refundCron)
}

// itoaDefault 将秒数转为字符串，非正数时取默认值。
func itoaDefault(v, def int) string {
	if v <= 0 {
		v = def
	}
	return strconv.Itoa(v)
}
