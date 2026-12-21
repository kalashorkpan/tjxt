// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"tianji/app/trade/api/internal/config"
	"tianji/app/trade/api/internal/handler"
	"tianji/app/trade/api/internal/logic"
	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/jwt"
	"tianji/pkg/middleware"
	"tianji/pkg/response"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/chain"
)

var configFile = flag.String("f", "etc/trade-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 统一响应结构 {code,msg,data,requestId}
	response.Init()

	// 初始化雪花 ID（订单 id 应用层生成，对齐 Java IdWorker）
	if err := snowflake.Init(c.Snowflake.Node); err != nil {
		panic("snowflake init failed: " + err.Error())
	}

	ctx := svc.NewServiceContext(c)

	// 加载 RSA 公钥，构建 JWT 鉴权中间件
	publicKey, err := jwt.LoadPublicKey(c.JwtAuth.PublicKeyPath)
	if err != nil {
		panic("load jwt public key failed: " + err.Error())
	}
	// DTM 分支回调由 DTM server 直接调用，不携带 JWT，加入白名单
	auth := middleware.NewAuthMiddleware(publicKey,
		"/dtm/order/create",
		"/dtm/order/compensate",
		"/dtm/coupon/writeoff",
		"/dtm/coupon/refund",
	)

	server := rest.MustNewServer(c.RestConf,
		rest.WithChain(chain.New(
			middleware.RequestIdMiddleware,
			auth.Handle,
		)),
	)
	defer server.Stop()

	handler.RegisterHandlers(server, ctx)
	// 注册 DTM SAGA 分支回调端点（独立注册，不改 goctl 生成的 routes.go）
	handler.RegisterDtmHandlers(server, ctx)

	// 启动退款定时任务（轮询「同意退款」申请，调用 pay 退款）
	startRefundJob(c, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

// startRefundJob 启动退款定时任务 goroutine（对齐 Java RefundJobHandler）。
func startRefundJob(c config.Config, ctx *svc.ServiceContext) {
	interval := c.Trade.RefundJobIntervalSeconds
	if interval <= 0 {
		interval = 30
	}
	batchSize := c.Trade.RefundJobBatchSize
	if batchSize <= 0 {
		batchSize = 2
	}

	go func() {
		ticker := time.NewTicker(time.Duration(interval) * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			// 定时任务上下文（不受请求取消影响）
			jobCtx := context.Background()
			if err := logic.ProcessAgreedRefunds(jobCtx, ctx, batchSize); err != nil {
				logx.Errorf("退款定时任务执行失败: %v", err)
			}
		}
	}()
}
