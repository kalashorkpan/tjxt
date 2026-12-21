// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/rpc/client/payservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyPayOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyPayOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyPayOrderLogic {
	return &ApplyPayOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ApplyPayOrder 支付申请：查询订单 → 校验状态 → 调 pay 服务申请支付单，返回支付二维码 url。
func (l *ApplyPayOrderLogic) ApplyPayOrder(req *types.PayApplyFormDTO) (resp string, err error) {
	orderId := req.OrderId
	// 1.查询订单
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, orderId)
	if err != nil {
		if err == model.ErrNotFound {
			return "", errcode.New("订单不存在")
		}
		return "", err
	}
	// 2.判断订单状态：仅待支付可发起支付
	if order.Status != OrderStatusNoPay {
		return "", errcode.New("订单已支付或已关闭")
	}
	// 3.判断是否超时
	if order.CreateTime.Unix()+int64(l.svcCtx.Config.Trade.PayOrderTTLMinutes)*60 < nowUnix() {
		return "", errcode.New("订单已超时，无法支付")
	}
	// 4.查询订单详情（取商品名作为 orderInfo）
	details, err := l.svcCtx.OrderDetailModel.ListByOrderId(l.ctx, orderId)
	if err != nil || len(details) == 0 {
		return "", errcode.New("订单不存在")
	}
	orderInfo := details[0].Name

	// 5.调 pay 服务申请支付单
	payResp, err := l.svcCtx.PayRpc.ApplyPayOrder(l.ctx, &payservice.ApplyPayOrderReq{
		BizOrderNo:     orderId,
		BizUserId:      order.UserId,
		Amount:         order.RealAmount,
		PayChannelCode: req.PayChannelCode,
		PayType:        4, // 扫码支付（对齐 PayType.NATIVE）
		OrderInfo:      orderInfo,
	})
	if err != nil {
		return "", err
	}
	return payResp.PayUrl, nil
}
