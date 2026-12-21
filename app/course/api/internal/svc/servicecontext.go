// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/course/api/internal/config"
	"tianji/app/course/model"
	"tianji/app/user/rpc/userservice"
)

type ServiceContext struct {
	Config config.Config
	// 课程域 model
	CourseModel          model.CourseModel
	CourseContentModel   model.CourseContentModel
	CategoryModel        model.CategoryModel
	CourseTeacherModel   model.CourseTeacherModel
	CourseCatalogueModel model.CourseCatalogueModel
	// UserRpc user 服务 RPC 客户端（查讲师详情）
	UserRpc userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:               c,
		CourseModel:          model.NewCourseModel(conn, c.Cache),
		CourseContentModel:   model.NewCourseContentModel(conn, c.Cache),
		CategoryModel:        model.NewCategoryModel(conn, c.Cache),
		CourseTeacherModel:   model.NewCourseTeacherModel(conn, c.Cache),
		CourseCatalogueModel: model.NewCourseCatalogueModel(conn, c.Cache),
		UserRpc:              userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
	}
}
