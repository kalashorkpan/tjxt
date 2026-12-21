// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMediaPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMediaPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMediaPageLogic {
	return &QueryMediaPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMediaPage 分页查询媒体列表。
func (l *QueryMediaPageLogic) QueryMediaPage(req *types.MediaQuery) (resp *types.MediaPageDTO, err error) {
	pageNo := int64(req.PageNo)
	pageSize := int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.MediaModel.CountByCondition(l.ctx, req.Keyword)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.MediaModel.FindByPage(l.ctx, req.Keyword, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.MediaVO, 0, len(list))
	for _, m := range list {
		vos = append(vos, types.MediaVO{
			Id:     m.Id,
			Name:   m.Filename,
			Url:    m.MediaUrl,
			Status: int(m.Status),
		})
	}

	pages := int64(0)
	if pageSize > 0 {
		pages = (total + pageSize - 1) / pageSize
	}
	return &types.MediaPageDTO{
		Total: total,
		Pages: pages,
		List:  vos,
	}, nil
}
