package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	// CourseMysql course 库（课程查询）
	CourseMysql struct {
		DataSource string
	}
	Cache cache.CacheConf
}
