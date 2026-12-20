// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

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

func (l *QueryNoticeTemplateLogic) QueryNoticeTemplate() (resp *types.NoticeTemplateDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
