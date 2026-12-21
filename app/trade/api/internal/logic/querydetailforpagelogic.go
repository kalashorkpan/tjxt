// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDetailForPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDetailForPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDetailForPageLogic {
	return &QueryDetailForPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryDetailForPageLogic) QueryDetailForPage(req *types.OrderDetailPageQuery) (resp *types.OrderDetailPageDTO, err error) {
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	orderId := req.OrderId
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	details, err := l.svcCtx.OrderDetailModel.ListByOrderIdPage(l.ctx, orderId, 0, offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.OrderDetailModel.CountByOrderId(l.ctx, orderId, 0)
	if err != nil {
		return nil, err
	}

	list := make([]types.OrderDetailPageVO, 0, len(details))
	for _, d := range details {
		list = append(list, types.OrderDetailPageVO{
			Id:      d.Id,
			OrderId: d.OrderId,
			Status:  int(d.Status),
		})
	}
	pages := (total + limit - 1) / limit
	return &types.OrderDetailPageDTO{
		Total: total,
		Pages: pages,
		List:  list,
	}, nil
}
