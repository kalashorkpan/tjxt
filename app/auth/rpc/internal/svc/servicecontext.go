package svc

import (
	"tianji/app/auth/model"
	"tianji/app/auth/rpc/internal/config"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config    config.Config
	RoleModel model.RoleModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:    c,
		RoleModel: model.NewRoleModel(conn, c.Cache),
	}
}
