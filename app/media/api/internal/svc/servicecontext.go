// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/media/api/internal/config"
	"tianji/app/media/model"
)

type ServiceContext struct {
	Config     config.Config
	MediaModel model.MediaModel
	FileModel  model.FileModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:     c,
		MediaModel: model.NewMediaModel(conn, c.Cache),
		FileModel:  model.NewFileModel(conn, c.Cache),
	}
}
