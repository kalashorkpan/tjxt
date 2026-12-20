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
	// todo: add your logic here and delete this line

	return
}
