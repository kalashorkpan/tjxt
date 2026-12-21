package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/course/model"
	"tianji/app/course/rpc/internal/config"
)

type ServiceContext struct {
	Config config.Config
	// 课程域 model
	CourseModel          model.CourseModel
	CategoryModel        model.CategoryModel
	CourseCatalogueModel model.CourseCatalogueModel
	CourseTeacherModel   model.CourseTeacherModel
	CourseSubjectModel   model.CourseSubjectModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:               c,
		CourseModel:          model.NewCourseModel(conn, c.Cache),
		CategoryModel:        model.NewCategoryModel(conn, c.Cache),
		CourseCatalogueModel: model.NewCourseCatalogueModel(conn, c.Cache),
		CourseTeacherModel:   model.NewCourseTeacherModel(conn, c.Cache),
		CourseSubjectModel:   model.NewCourseSubjectModel(conn, c.Cache),
	}
}
