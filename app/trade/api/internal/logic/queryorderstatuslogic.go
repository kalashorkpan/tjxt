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

type QueryOrderStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderStatusLogic {
	return &QueryOrderStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryOrderStatus 查询订单支付状态。
func (l *QueryOrderStatusLogic) QueryOrderStatus(idStr string) (resp *types.PlaceOrderResultVO, err error) {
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
	// 计算超时时间
	var outTime int64
	if order.Status == OrderStatusNoPay {
		outTime = order.CreateTime.Unix() + int64(l.svcCtx.Config.Trade.PayOrderTTLMinutes)*60
	}
	return &types.PlaceOrderResultVO{
		OrderId:    orderId,
		PayAmount:  order.RealAmount,
		PayOutTime: outTime,
		Status:     order.Status,
	}, nil
}
