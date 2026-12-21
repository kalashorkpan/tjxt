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
	// 课程域 model（正式表）
	CourseModel          model.CourseModel
	CourseContentModel   model.CourseContentModel
	CategoryModel        model.CategoryModel
	CourseTeacherModel   model.CourseTeacherModel
	CourseCatalogueModel model.CourseCatalogueModel
	CourseSubjectModel   model.CourseSubjectModel
	// 课程域 model（草稿表）
	CourseDraftModel          model.CourseDraftModel
	CourseContentDraftModel   model.CourseContentDraftModel
	CourseCatalogueDraftModel model.CourseCatalogueDraftModel
	CourseTeacherDraftModel   model.CourseTeacherDraftModel
	CourseCataSubjectDraftModel model.CourseCataSubjectDraftModel
	// 题目/分类 model
	SubjectModel         model.SubjectModel
	SubjectCategoryModel model.SubjectCategoryModel
	// UserRpc user 服务 RPC 客户端（查讲师详情）
	UserRpc userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:                      c,
		CourseModel:                 model.NewCourseModel(conn, c.Cache),
		CourseContentModel:          model.NewCourseContentModel(conn, c.Cache),
		CategoryModel:               model.NewCategoryModel(conn, c.Cache),
		CourseTeacherModel:          model.NewCourseTeacherModel(conn, c.Cache),
		CourseCatalogueModel:        model.NewCourseCatalogueModel(conn, c.Cache),
		CourseSubjectModel:          model.NewCourseSubjectModel(conn, c.Cache),
		CourseDraftModel:            model.NewCourseDraftModel(conn, c.Cache),
		CourseContentDraftModel:     model.NewCourseContentDraftModel(conn, c.Cache),
		CourseCatalogueDraftModel:   model.NewCourseCatalogueDraftModel(conn, c.Cache),
		CourseTeacherDraftModel:     model.NewCourseTeacherDraftModel(conn, c.Cache),
		CourseCataSubjectDraftModel: model.NewCourseCataSubjectDraftModel(conn, c.Cache),
		SubjectModel:                model.NewSubjectModel(conn, c.Cache),
		SubjectCategoryModel:        model.NewSubjectCategoryModel(conn, c.Cache),
		UserRpc:                     userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
	}
}
