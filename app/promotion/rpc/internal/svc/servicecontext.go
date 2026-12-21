package svc

import (
	"tianji/app/promotion/model"
	"tianji/app/promotion/rpc/internal/config"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config          config.Config
	UserCouponModel model.UserCouponModel
	CouponModel     model.CouponModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:          c,
		UserCouponModel: model.NewUserCouponModel(conn, c.Cache),
		CouponModel:     model.NewCouponModel(conn, c.Cache),
	}
}
