// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNoticeTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNoticeTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNoticeTaskLogic {
	return &QueryNoticeTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNoticeTaskLogic) QueryNoticeTask() (resp *types.NoticeTaskDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
