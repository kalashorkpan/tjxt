// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"

	"tianji/app/user/api/internal/config"
	"tianji/app/user/api/internal/handler"
	"tianji/app/user/api/internal/svc"
	"tianji/pkg/jwt"
	"tianji/pkg/middleware"
	"tianji/pkg/response"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/chain"
)

var configFile = flag.String("f", "etc/user-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 统一响应结构 {code,msg,data,requestId}
	response.Init()

	ctx := svc.NewServiceContext(c)

	// 加载 RSA 公钥，构建 JWT 鉴权中间件
	publicKey, err := jwt.LoadPublicKey(c.JwtAuth.PublicKeyPath)
	if err != nil {
		panic("load jwt public key failed: " + err.Error())
	}
	auth := middleware.NewAuthMiddleware(publicKey,
		// 免登录白名单（对齐 Java gateway excludePaths）
		"POST:/students/register",
		"POST:/users/detail/*",
		"GET:/users/checkCellphone",
	)

	server := rest.MustNewServer(c.RestConf,
		rest.WithChain(chain.New(
			middleware.RequestIdMiddleware,
			auth.Handle,
		)),
	)
	defer server.Stop()

	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
