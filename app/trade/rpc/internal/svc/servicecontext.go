package svc

import (
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/learning/rpc/client/learningservice"
	"tianji/app/trade/model"
	"tianji/app/trade/rpc/internal/config"
	"tianji/pkg/mqx"
)

type ServiceContext struct {
	Config           config.Config
	OrderModel       model.OrderModel
	OrderDetailModel model.OrderDetailModel
	// LearningRpc learning 服务 RPC 客户端（报名成功生成课表，MQ 不可用时的兜底）
	LearningRpc learningservice.LearningService
	MqPublisher *mqx.Publisher
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	var publisher *mqx.Publisher
	if c.RabbitMQ.URL != "" {
		if p, e := mqx.NewPublisher(c.RabbitMQ.URL); e != nil {
			logx.Errorf("trade rpc: connect rabbitmq failed, fallback to rpc: %v", e)
		} else {
			publisher = p
		}
	}

	return &ServiceContext{
		Config:           c,
		OrderModel:       model.NewOrderModel(conn, c.Cache),
		OrderDetailModel: model.NewOrderDetailModel(conn, c.Cache),
		LearningRpc:      learningservice.NewLearningService(zrpc.MustNewClient(c.LearningRpc)),
		MqPublisher:      publisher,
	}
}
