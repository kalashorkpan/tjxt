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
	// todo: add your logic here and delete this line

	return
}
