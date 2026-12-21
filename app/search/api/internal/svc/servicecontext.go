// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/search/api/internal/config"
	"tianji/app/search/model"
	"tianji/app/user/rpc/userservice"
)

type ServiceContext struct {
	Config config.Config
	// 课程域（直连 course 库）
	CourseQueryModel   *model.CourseQueryModel
	CategoryQueryModel *model.CategoryQueryModel
	// 销量（直连 trade 库）
	SoldQueryModel *model.SoldQueryModel
	// 兴趣（直连 search 库）
	InterestsModel model.InterestsModel
	// UserRpc user 服务 RPC 客户端（查讲师详情）
	UserRpc userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	courseConn := sqlx.NewMysql(c.CourseMysql.DataSource)
	tradeConn := sqlx.NewMysql(c.TradeMysql.DataSource)
	searchConn := sqlx.NewMysql(c.SearchMysql.DataSource)

	return &ServiceContext{
		Config:             c,
		CourseQueryModel:   model.NewCourseQueryModel(courseConn),
		CategoryQueryModel: model.NewCategoryQueryModel(courseConn),
		SoldQueryModel:     model.NewSoldQueryModel(tradeConn),
		InterestsModel:     model.NewInterestsModel(searchConn, c.Cache),
		UserRpc:            userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
	}
}
