// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMessageTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMessageTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMessageTemplatesLogic {
	return &QueryMessageTemplatesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMessageTemplatesLogic) QueryMessageTemplates(req *types.PageQuery) (resp *types.MessageTemplatePageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.MessageTemplateModel.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.MessageTemplateModel.FindByPage(l.ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.MessageTemplateDTO, 0, len(list))
	for _, t := range list {
		vos = append(vos, types.MessageTemplateDTO{Id: t.Id, Title: t.Name, Content: t.Content})
	}
	return &types.MessageTemplatePageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
