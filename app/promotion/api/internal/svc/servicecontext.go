// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/promotion/api/internal/config"
	"tianji/app/promotion/model"
)

type ServiceContext struct {
	Config           config.Config
	CouponModel      model.CouponModel
	CouponScopeModel model.CouponScopeModel
	UserCouponModel  model.UserCouponModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:           c,
		CouponModel:      model.NewCouponModel(conn, c.Cache),
		CouponScopeModel: model.NewCouponScopeModel(conn, c.Cache),
		UserCouponModel:  model.NewUserCouponModel(conn, c.Cache),
	}
}
