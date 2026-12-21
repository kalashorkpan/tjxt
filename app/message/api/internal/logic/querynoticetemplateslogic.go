// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNoticeTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNoticeTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNoticeTemplatesLogic {
	return &QueryNoticeTemplatesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNoticeTemplatesLogic) QueryNoticeTemplates(req *types.PageQuery) (resp *types.NoticeTemplatePageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.NoticeTemplateModel.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.NoticeTemplateModel.FindByPage(l.ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.NoticeTemplateDTO, 0, len(list))
	for _, t := range list {
		vos = append(vos, types.NoticeTemplateDTO{Id: t.Id, Title: t.Name})
	}
	return &types.NoticeTemplatePageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
