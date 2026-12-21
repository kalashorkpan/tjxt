// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNoticeTasksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNoticeTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNoticeTasksLogic {
	return &QueryNoticeTasksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNoticeTasksLogic) QueryNoticeTasks(req *types.PageQuery) (resp *types.NoticeTaskPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.NoticeTaskModel.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.NoticeTaskModel.FindByPage(l.ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.NoticeTaskDTO, 0, len(list))
	for _, t := range list {
		vos = append(vos, types.NoticeTaskDTO{Id: t.Id, Status: int(t.Finished)})
	}
	return &types.NoticeTaskPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
