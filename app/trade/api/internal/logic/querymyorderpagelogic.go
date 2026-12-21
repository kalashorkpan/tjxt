// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyOrderPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyOrderPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyOrderPageLogic {
	return &QueryMyOrderPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyOrderPage 分页查询我的订单（含明细）。
func (l *QueryMyOrderPageLogic) QueryMyOrderPage(req *types.OrderPageQuery) (resp *types.OrderPageDTO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	status := int64(req.Status)
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	// 1.查询订单
	orders, err := l.svcCtx.OrderModel.FindByUserIdPage(l.ctx, userId, status, offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.OrderModel.CountByUserId(l.ctx, userId, status)
	if err != nil {
		return nil, err
	}

	// 2.查询明细
	var orderIds []int64
	for _, o := range orders {
		orderIds = append(orderIds, o.Id)
	}
	details, err := l.svcCtx.OrderDetailModel.ListByOrderIds(l.ctx, orderIds)
	if err != nil {
		return nil, err
	}
	detailMap := make(map[int64][]types.OrderDetailVO)
	for _, d := range details {
		detailMap[d.OrderId] = append(detailMap[d.OrderId], types.OrderDetailVO{
			Id:            d.Id,
			OrderId:       d.OrderId,
			CourseId:      d.CourseId,
			Name:          d.Name,
			CoverUrl:      d.CoverUrl,
			Price:         d.Price,
			RealPayAmount: d.RealPayAmount,
			RefundStatus:  nullInt64ToInt64(d.RefundStatus),
		})
	}

	// 3.组装
	list := make([]types.OrderPageVO, 0, len(orders))
	for _, o := range orders {
		list = append(list, types.OrderPageVO{
			Id:          o.Id,
			CreateTime:  o.CreateTime.Unix(),
			RealAmount:  o.RealAmount,
			TotalAmount: o.TotalAmount,
			Status:      o.Status,
			StatusDesc:  orderStatusDesc[o.Status],
			Details:     detailMap[o.Id],
		})
	}
	pages := (total + limit - 1) / limit
	return &types.OrderPageDTO{
		Total: total,
		Pages: pages,
		List:  list,
	}, nil
}
