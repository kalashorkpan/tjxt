// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"

	"tianji/app/pay/api/internal/config"
	"tianji/app/pay/api/internal/handler"
	"tianji/app/pay/api/internal/svc"
	"tianji/pkg/jwt"
	"tianji/pkg/middleware"
	"tianji/pkg/response"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/chain"
)

var configFile = flag.String("f", "etc/pay-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 统一响应结构 {code,msg,data,requestId}
	response.Init()

	// 初始化雪花 ID（支付单号应用层生成）
	if err := snowflake.Init(c.Snowflake.Node); err != nil {
		panic("snowflake init failed: " + err.Error())
	}

	ctx := svc.NewServiceContext(c)

	// 加载 RSA 公钥，构建 JWT 鉴权中间件
	// 第三方支付回调接口（/notify/**）免登录，其余接口需登录
	publicKey, err := jwt.LoadPublicKey(c.JwtAuth.PublicKeyPath)
	if err != nil {
		panic("load jwt public key failed: " + err.Error())
	}
	auth := middleware.NewAuthMiddleware(publicKey,
		"POST:/notify/aliPay",
		"POST:/notify/wxPay",
		"POST:/notify/refund/wxPay",
		// DTM MSG 分支回调，DTM server 直调无 JWT
		"POST:/dtm/pay/notify-trade",
		"GET:/dtm/pay/query-prepared",
	)

	server := rest.MustNewServer(c.RestConf,
		rest.WithChain(chain.New(
			middleware.RequestIdMiddleware,
			auth.Handle,
		)),
	)
	defer server.Stop()

	handler.RegisterHandlers(server, ctx)
	// 注册 DTM MSG 分支回调端点
	handler.RegisterDtmHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
