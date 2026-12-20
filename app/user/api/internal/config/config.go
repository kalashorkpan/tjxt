package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Cache     cache.CacheConf
	Snowflake SnowflakeConf
	JwtAuth   JwtAuthConf
}

type SnowflakeConf struct {
	Node int64 // 雪花节点ID，多实例部署需唯一
}

type JwtAuthConf struct {
	AccessSecret string
	AccessExpire int64
}
