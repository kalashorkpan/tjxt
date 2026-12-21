package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/learning/rpc/client/learningservice"
	"tianji/app/trade/model"
	"tianji/app/trade/rpc/internal/config"
)

type ServiceContext struct {
	Config           config.Config
	OrderModel       model.OrderModel
	OrderDetailModel model.OrderDetailModel
	// LearningRpc learning 服务 RPC 客户端（报名成功生成课表）
	LearningRpc learningservice.LearningService
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:           c,
		OrderModel:       model.NewOrderModel(conn, c.Cache),
		OrderDetailModel: model.NewOrderDetailModel(conn, c.Cache),
		LearningRpc:      learningservice.NewLearningService(zrpc.MustNewClient(c.LearningRpc)),
	}
}
