package svc

import (
	"database/sql"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/pay/api/internal/config"
	"tianji/app/pay/model"
	"tianji/app/trade/rpc/client/tradeservice"
)

type ServiceContext struct {
	Config           config.Config
	DB               *sql.DB
	PayOrderModel    model.PayOrderModel
	PayChannelModel  model.PayChannelModel
	RefundOrderModel model.RefundOrderModel
	TradeRpc         tradeservice.TradeService
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	rawDB, err := conn.RawDB()
	if err != nil {
		panic("pay api: get raw db failed: " + err.Error())
	}

	return &ServiceContext{
		Config:           c,
		DB:               rawDB,
		PayOrderModel:    model.NewPayOrderModel(conn, c.Cache),
		PayChannelModel:  model.NewPayChannelModel(conn, c.Cache),
		RefundOrderModel: model.NewRefundOrderModel(conn, c.Cache),
		TradeRpc:         tradeservice.NewTradeService(zrpc.MustNewClient(c.TradeRpc)),
	}
}
