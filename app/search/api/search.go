// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"

	"tianji/app/search/api/internal/config"
	"tianji/app/search/api/internal/handler"
	"tianji/app/search/api/internal/svc"
	"tianji/pkg/jwt"
	"tianji/pkg/middleware"
	"tianji/pkg/response"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/chain"
)

var configFile = flag.String("f", "etc/search-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 统一响应结构 {code,msg,data,requestId}
	response.Init()

	// 加载 RSA 公钥，构建可选鉴权中间件（白名单模式：默认放行，仅 interests 接口在 logic 层校验）
	publicKey, err := jwt.LoadPublicKey(c.JwtAuth.PublicKeyPath)
	if err != nil {
		panic("load jwt public key failed: " + err.Error())
	}
	optionalAuth := middleware.NewOptionalAuthMiddleware(publicKey)

	server := rest.MustNewServer(c.RestConf,
		rest.WithChain(chain.New(
			middleware.RequestIdMiddleware,
			optionalAuth.Handle,
		)),
	)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
