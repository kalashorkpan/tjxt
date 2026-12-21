package logic

import (
	"context"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/model"
	"tianji/app/trade/rpc/client/tradeservice"
)

type HandleAliPayNotifyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleAliPayNotifyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleAliPayNotifyLogic {
	return &HandleAliPayNotifyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// HandleAliPayNotify 处理支付宝支付回调（Mock 渠道，表单参数）。
// 核心流程与微信回调一致：解析 → 幂等 → 金额校验 → 更新支付单 → 通知 trade。
func (l *HandleAliPayNotifyLogic) HandleAliPayNotify(r *http.Request) (resp string, err error) {
	// 1.解析表单参数（Mock 简化，真实场景先验签）
	if err := r.ParseForm(); err != nil {
		return "fail", err
	}
	tradeStatus := r.FormValue("trade_status")
	if tradeStatus != "" && tradeStatus != "TRADE_SUCCESS" {
		// 非成功通知，忽略
		return "success", nil
	}

	outTradeNo := r.FormValue("out_trade_no")
	amountStr := r.FormValue("total_amount") // 支付宝单位为元，需乘 100 转分

	tradingOrderNo, err := parseInt64(outTradeNo)
	if err != nil {
		return "fail", errcodeNew("回调参数不合法")
	}
	// 支付宝金额单位是元，转分（简单处理：截断小数乘 100）
	var amount int64
	if amountStr != "" {
		if f, e := parseFloat(amountStr); e == nil {
			amount = int64(f * 100)
		}
	}

	successTime := time.Now()
	if notifyTime := r.FormValue("notify_time"); notifyTime != "" {
		if t, e := time.Parse("2006-01-02 15:04:05", notifyTime); e == nil {
			successTime = t
		}
	}

	// 2.校验通知数据 + 幂等 + 金额
	payOrder, err := l.checkNotifyData(tradingOrderNo, amount, successTime)
	if err != nil {
		return "fail", err
	}
	if payOrder == nil {
		return "success", nil
	}

	// 3.通知 trade 处理支付成功
	if _, err := l.svcCtx.TradeRpc.HandlePaySuccess(l.ctx, &tradeservice.HandlePaySuccessReq{
		BizOrderId:  payOrder.BizOrderNo,
		PayOrderNo:  payOrder.PayOrderNo,
		PayChannel:  payOrder.PayChannelCode,
		SuccessTime: successTime.Unix(),
	}); err != nil {
		l.Errorf("通知 trade 支付成功失败: %v", err)
		return "fail", err
	}

	return "success", nil
}

// checkNotifyData 校验通知数据 + 幂等处理。
func (l *HandleAliPayNotifyLogic) checkNotifyData(tradingOrderNo, amount int64, successTime time.Time) (*model.PayOrder, error) {
	if tradingOrderNo == 0 || amount == 0 {
		return nil, errcodeNew("回调参数不合法")
	}
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByPayOrderNo(l.ctx, tradingOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	if payOrder.Status == PayStatusTradeSuccess || payOrder.Status == PayStatusTradeClosed {
		return nil, nil
	}
	if payOrder.Amount != amount {
		return nil, errcodeNew("支付宝通知的金额有误")
	}
	success, err := l.svcCtx.PayOrderModel.MarkPaySuccess(l.ctx, payOrder.Id, successTime)
	if err != nil {
		return nil, err
	}
	if !success {
		return nil, nil
	}
	return payOrder, nil
}
