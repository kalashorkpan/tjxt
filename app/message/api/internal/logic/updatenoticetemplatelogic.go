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

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateNoticeTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateNoticeTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateNoticeTemplateLogic {
	return &UpdateNoticeTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateNoticeTemplateLogic) UpdateNoticeTemplate(req *types.NoticeTemplateFormDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	t, err := l.svcCtx.NoticeTemplateModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return notFoundErr()
		}
		return err
	}
	t.Name = req.Title
	t.Title = sqlNullString(req.Title)
	t.Content = req.Content
	t.Updater = authctx.UserID(l.ctx)
	if err := l.svcCtx.NoticeTemplateModel.Update(l.ctx, t); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
