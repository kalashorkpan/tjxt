package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/user/api/internal/config"
	"tianji/app/user/model"
	"tianji/pkg/snowflake"
)

type ServiceContext struct {
	Config     config.Config
	UserModel  model.UserModel
	UserDetail model.UserDetailModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化雪花 ID 节点
	if err := snowflake.Init(c.Snowflake.Node); err != nil {
		panic(err)
	}

	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:     c,
		UserModel:  model.NewUserModel(conn, c.Cache),
		UserDetail: model.NewUserDetailModel(conn, c.Cache),
	}
}
