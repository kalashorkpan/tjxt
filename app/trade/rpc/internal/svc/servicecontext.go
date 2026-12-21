package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/trade/model"
	"tianji/app/trade/rpc/internal/config"
)

type ServiceContext struct {
	Config           config.Config
	OrderModel       model.OrderModel
	OrderDetailModel model.OrderDetailModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:           c,
		OrderModel:       model.NewOrderModel(conn, c.Cache),
		OrderDetailModel: model.NewOrderDetailModel(conn, c.Cache),
	}
}
