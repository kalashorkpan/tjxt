// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"

	"tianji/app/trade/api/internal/config"
	"tianji/app/trade/api/internal/handler"
	"tianji/app/trade/api/internal/logic"
	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/jwt"
	"tianji/pkg/middleware"
	"tianji/pkg/response"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/conf"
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
		"POST:/dtm/order/create",
		"POST:/dtm/order/compensate",
		"POST:/dtm/coupon/writeoff",
		"POST:/dtm/coupon/refund",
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

	// 启动 Asynq 定时任务（退款轮询 + 订单超时关闭）
	logic.StartAsynqWorkers(ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
