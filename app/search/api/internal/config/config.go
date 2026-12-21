// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	// CourseMysql course 库（课程/分类/讲师）
	CourseMysql struct {
		DataSource string
	}
	// TradeMysql trade 库（订单明细/销量统计）
	TradeMysql struct {
		DataSource string
	}
	// SearchMysql search 库（用户兴趣表 interests）
	SearchMysql struct {
		DataSource string
	}
	Cache   cache.CacheConf
	UserRpc zrpc.RpcClientConf
	JwtAuth JwtAuthConf
	// TopNumber 推荐 TopN 数量（对齐 Java tj.interests.topNumber）
	TopNumber int `json:",default=10"`
}

type JwtAuthConf struct {
	PublicKeyPath string
}
