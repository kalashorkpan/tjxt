package svc

import (
	"tianji/app/remark/model"
	"tianji/app/remark/rpc/internal/config"

	"github.com/redis/go-redis/v9"
)

type ServiceContext struct {
	Config           config.Config
	LikedRecordModel model.LikedRecordModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	rdb := redis.NewClient(&redis.Options{
		Addr:     c.RedisClient.Addr,
		Password: c.RedisClient.Pass,
		DB:       c.RedisClient.DB,
	})

	return &ServiceContext{
		Config:           c,
		LikedRecordModel: model.NewLikedRecordModel(rdb),
	}
}
