// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"tianji/app/data/api/internal/config"

	"github.com/redis/go-redis/v9"
)

type ServiceContext struct {
	Config config.Config
	Redis  *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	rdb := redis.NewClient(&redis.Options{
		Addr:     c.Redis.Addr,
		Password: c.Redis.Pass,
		DB:       c.Redis.DB,
	})
	return &ServiceContext{
		Config: c,
		Redis:  rdb,
	}
}
