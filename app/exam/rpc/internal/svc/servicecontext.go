package svc

import (
	"tianji/app/exam/model"
	"tianji/app/exam/rpc/internal/config"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config              config.Config
	QuestionModel       model.QuestionModel
	QuestionBizModel    model.QuestionBizModel
	QuestionDetailModel model.QuestionDetailModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:              c,
		QuestionModel:       model.NewQuestionModel(conn, c.Cache),
		QuestionBizModel:    model.NewQuestionBizModel(conn, c.Cache),
		QuestionDetailModel: model.NewQuestionDetailModel(conn, c.Cache),
	}
}
