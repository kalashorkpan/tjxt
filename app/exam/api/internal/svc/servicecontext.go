// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/exam/api/internal/config"
	"tianji/app/exam/model"
)

type ServiceContext struct {
	Config              config.Config
	QuestionModel       model.QuestionModel
	QuestionDetailModel model.QuestionDetailModel
	QuestionBizModel    model.QuestionBizModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:              c,
		QuestionModel:       model.NewQuestionModel(conn, c.Cache),
		QuestionDetailModel: model.NewQuestionDetailModel(conn, c.Cache),
		QuestionBizModel:    model.NewQuestionBizModel(conn, c.Cache),
	}
}
