// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveMessageTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveMessageTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveMessageTemplateLogic {
	return &SaveMessageTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveMessageTemplateLogic) SaveMessageTemplate(req *types.MessageTemplateFormDTO) (resp int64, err error) {
	id := req.Id
	if id == 0 {
		id = snowflake.Next()
	}
	m := &model.MessageTemplate{
		Id:       id,
		Name:     req.Title,
		Content:  req.Content,
		Status:   1, // 默认启用
		Creater:  authctx.UserID(l.ctx),
		Updater:  authctx.UserID(l.ctx),
	}
	if _, err := l.svcCtx.MessageTemplateModel.Insert(l.ctx, m); err != nil {
		return 0, errcode.ErrDbSave
	}
	return id, nil
}
