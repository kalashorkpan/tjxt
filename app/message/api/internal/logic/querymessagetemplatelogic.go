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

type QueryMessageTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMessageTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMessageTemplateLogic {
	return &QueryMessageTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMessageTemplateLogic) QueryMessageTemplate(id int64) (resp *types.MessageTemplateDTO, err error) {
	t, err := l.svcCtx.MessageTemplateModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.MessageTemplateDTO{Id: t.Id, Title: t.Name, Content: t.Content}, nil
}
