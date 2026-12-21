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

func (l *QueryNoticeTaskLogic) QueryNoticeTask(id int64) (resp *types.NoticeTaskDTO, err error) {
	t, err := l.svcCtx.NoticeTaskModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.NoticeTaskDTO{Id: t.Id, Status: int(t.Finished)}, nil
}
