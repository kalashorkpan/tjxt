// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundApplyByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundApplyByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundApplyByPageLogic {
	return &QueryRefundApplyByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryRefundApplyByPage 分页查询退款申请，对齐 Java RefundApplyServiceImpl.queryRefundApplyByPage。
func (l *QueryRefundApplyByPageLogic) QueryRefundApplyByPage(req *types.RefundApplyPageQuery) (resp *types.RefundApplyPageDTO, err error) {
	pageNo := req.PageNo
	if pageNo <= 0 {
		pageNo = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := int64((pageNo - 1) * pageSize)

	list, total, err := l.svcCtx.RefundApplyModel.FindByPage(l.ctx, int64(req.Status), offset, int64(pageSize))
	if err != nil {
		return nil, err
	}

	vos := make([]types.RefundApplyPageVO, 0, len(list))
	for _, a := range list {
		vos = append(vos, types.RefundApplyPageVO{
			Id:     a.Id,
			Status: int(a.Status),
		})
	}

	pages := int64(0)
	if pageSize > 0 {
		pages = (total + int64(pageSize) - 1) / int64(pageSize)
	}

	return &types.RefundApplyPageDTO{
		Total: total,
		Pages: pages,
		List:  vos,
	}, nil
}
