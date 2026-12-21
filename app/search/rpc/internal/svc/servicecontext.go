package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/search/model"
	"tianji/app/search/rpc/internal/config"
)

type ServiceContext struct {
	Config config.Config
	// CourseQueryModel 课程查询模型（直连 course 库）
	CourseQueryModel *model.CourseQueryModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	courseConn := sqlx.NewMysql(c.CourseMysql.DataSource)
	return &ServiceContext{
		Config:           c,
		CourseQueryModel: model.NewCourseQueryModel(courseConn),
	}
}
