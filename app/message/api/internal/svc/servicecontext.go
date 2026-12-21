// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"tianji/app/message/api/internal/config"
	"tianji/app/message/model"
)

type ServiceContext struct {
	Config                   config.Config
	MessageTemplateModel     model.MessageTemplateModel
	NoticeTaskModel          model.NoticeTaskModel
	NoticeTemplateModel      model.NoticeTemplateModel
	SmsThirdPlatformModel    model.SmsThirdPlatformModel
	UserInboxModel           model.UserInboxModel
	PublicNoticeModel        model.PublicNoticeModel
	NoticeTaskTargetModel    model.NoticeTaskTargetModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:                c,
		MessageTemplateModel:  model.NewMessageTemplateModel(conn, c.Cache),
		NoticeTaskModel:       model.NewNoticeTaskModel(conn, c.Cache),
		NoticeTemplateModel:   model.NewNoticeTemplateModel(conn, c.Cache),
		SmsThirdPlatformModel: model.NewSmsThirdPlatformModel(conn, c.Cache),
		UserInboxModel:        model.NewUserInboxModel(conn, c.Cache),
		PublicNoticeModel:     model.NewPublicNoticeModel(conn, c.Cache),
		NoticeTaskTargetModel: model.NewNoticeTaskTargetModel(conn, c.Cache),
	}
}
