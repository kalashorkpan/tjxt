package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/user/model"
	"tianji/app/user/rpc/internal/config"
)

type ServiceContext struct {
	Config     config.Config
	UserModel  model.UserModel
	UserDetail model.UserDetailModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:     c,
		UserModel:  model.NewUserModel(conn, c.Cache),
		UserDetail: model.NewUserDetailModel(conn, c.Cache),
	}
}
