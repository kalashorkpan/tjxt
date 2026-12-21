// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryOrderByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderByIdLogic {
	return &QueryOrderByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryOrderById 查询订单详情（含明细 + 进度节点）。
func (l *QueryOrderByIdLogic) QueryOrderById(idStr string) (resp *types.OrderVO, err error) {
	orderId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, orderId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("订单不存在")
		}
		return nil, err
	}
	// 查询明细
	details, err := l.svcCtx.OrderDetailModel.ListByOrderId(l.ctx, orderId)
	if err != nil {
		return nil, err
	}
	dvs := make([]types.OrderDetailVO, 0, len(details))
	for _, d := range details {
		dvs = append(dvs, types.OrderDetailVO{
			Id:            d.Id,
			OrderId:       d.OrderId,
			CourseId:      d.CourseId,
			Name:          d.Name,
			CoverUrl:      d.CoverUrl,
			Price:         d.Price,
			RealPayAmount: d.RealPayAmount,
			RefundStatus:  nullInt64ToInt64(d.RefundStatus),
			CanRefund:     order.Status == OrderStatusPayed,
		})
	}
	// 进度节点（简化：下单 + 当前状态）
	progressNodes := []types.OrderProgressNodeVO{
		{Title: "下单", Time: order.CreateTime.Unix()},
		{Title: orderStatusDesc[order.Status]},
	}
	return &types.OrderVO{
		Id:             order.Id,
		CreateTime:     order.CreateTime.Unix(),
		RealAmount:     order.RealAmount,
		TotalAmount:    order.TotalAmount,
		DiscountAmount: order.DiscountAmount,
		Status:         order.Status,
		StatusDesc:     orderStatusDesc[order.Status],
		Message:        order.Message,
		ProgressNodes:  progressNodes,
		Details:        dvs,
	}, nil
}
