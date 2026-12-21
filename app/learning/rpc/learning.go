package main

import (
	"flag"
	"fmt"

	"tianji/app/learning/rpc/internal/config"
	"tianji/app/learning/rpc/internal/mqconsumer"
	learningserviceServer "tianji/app/learning/rpc/internal/server/learningservice"
	"tianji/app/learning/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/learning.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		learning.RegisterLearningServiceServer(grpcServer, learningserviceServer.NewLearningServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	// 启动 RabbitMQ 课表事件消费者（报名/退课异步解耦，失败由 MQ 重试）
	go func() {
		if err := mqconsumer.Start(ctx); err != nil {
			logx.Errorf("learning mq consumer 停止: %v", err)
		}
	}()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
