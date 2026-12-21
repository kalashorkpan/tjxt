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

type UpdateNoticeTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateNoticeTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateNoticeTaskLogic {
	return &UpdateNoticeTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateNoticeTaskLogic) UpdateNoticeTask(req *types.NoticeTaskFormDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	t, err := l.svcCtx.NoticeTaskModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return notFoundErr()
		}
		return err
	}
	if req.TemplateId != 0 {
		t.TemplateId = req.TemplateId
	}
	t.Updater = authctx.UserID(l.ctx)
	if err := l.svcCtx.NoticeTaskModel.Update(l.ctx, t); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
