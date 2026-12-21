// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNoticeTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNoticeTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNoticeTemplateLogic {
	return &QueryNoticeTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNoticeTemplateLogic) QueryNoticeTemplate(id int64) (resp *types.NoticeTemplateDTO, err error) {
	t, err := l.svcCtx.NoticeTemplateModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.NoticeTemplateDTO{Id: t.Id, Title: t.Name}, nil
}
