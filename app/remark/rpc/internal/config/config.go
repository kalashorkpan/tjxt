package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	RedisClient struct {
		Addr string
		Pass string `json:",optional"`
		DB   int    `json:",default=0"`
	}
}
