// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCouponByPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCouponByPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCouponByPageLogic {
	return &QueryCouponByPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryCouponByPage 分页查询优惠券。
func (l *QueryCouponByPageLogic) QueryCouponByPage(req *types.CouponQuery) (resp *types.CouponPageDTO, err error) {
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	coupons, err := l.svcCtx.CouponModel.FindByPage(l.ctx, int64(req.Status), offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.CouponModel.CountByStatus(l.ctx, int64(req.Status))
	if err != nil {
		return nil, err
	}

	list := make([]types.CouponPageVO, 0, len(coupons))
	for _, c := range coupons {
		list = append(list, types.CouponPageVO{
			Id:     c.Id,
			Name:   c.Name,
			Status: int(c.Status),
		})
	}
	pages := (total + limit - 1) / limit
	return &types.CouponPageDTO{Total: total, Pages: pages, List: list}, nil
}
