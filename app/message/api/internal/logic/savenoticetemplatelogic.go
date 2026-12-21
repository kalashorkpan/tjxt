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

type SaveNoticeTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveNoticeTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveNoticeTemplateLogic {
	return &SaveNoticeTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveNoticeTemplateLogic) SaveNoticeTemplate(req *types.NoticeTemplateFormDTO) (resp int64, err error) {
	id := req.Id
	if id == 0 {
		id = snowflake.Next()
	}
	m := &model.NoticeTemplate{
		Id:      id,
		Name:    req.Title,
		Title:   sqlNullString(req.Title),
		Content: req.Content,
		Status:  1, // 使用中
		Creater: authctx.UserID(l.ctx),
		Updater: authctx.UserID(l.ctx),
	}
	if _, err := l.svcCtx.NoticeTemplateModel.Insert(l.ctx, m); err != nil {
		return 0, errcode.ErrDbSave
	}
	return id, nil
}
