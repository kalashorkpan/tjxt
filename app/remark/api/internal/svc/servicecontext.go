// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"tianji/app/remark/api/internal/config"
	"tianji/app/remark/model"

	"github.com/redis/go-redis/v9"
)

type ServiceContext struct {
	Config           config.Config
	LikedRecordModel model.LikedRecordModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	rdb := redis.NewClient(&redis.Options{
		Addr:     c.Redis.Addr,
		Password: c.Redis.Pass,
		DB:       c.Redis.DB,
	})

	return &ServiceContext{
		Config:           c,
		LikedRecordModel: model.NewLikedRecordModel(rdb),
	}
}
