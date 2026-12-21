package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/pay/model"
	"tianji/app/pay/rpc/internal/config"
)

type ServiceContext struct {
	Config          config.Config
	PayOrderModel   model.PayOrderModel
	PayChannelModel model.PayChannelModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:          c,
		PayOrderModel:   model.NewPayOrderModel(conn, c.Cache),
		PayChannelModel: model.NewPayChannelModel(conn, c.Cache),
	}
}
