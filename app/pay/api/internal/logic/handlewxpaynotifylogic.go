package logic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/model"
	"tianji/app/trade/rpc/client/tradeservice"
)

type HandleWxPayNotifyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleWxPayNotifyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleWxPayNotifyLogic {
	return &HandleWxPayNotifyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// wxNotifyBody 微信支付回调 body（Mock 渠道简化，真实场景为加密的 resource 结构）。
type wxNotifyBody struct {
	OutTradeNo  string `json:"out_trade_no"`
	Amount      int64  `json:"amount"`       // 支付金额（分）
	SuccessTime string `json:"success_time"` // 支付成功时间 RFC3339
	EventType   string `json:"event_type"`
}

// HandleWxPayNotify 处理微信支付回调（Mock 渠道：无验签，直接解析 body）。
// 核心流程：解析 → 幂等校验 → 金额校验 → 更新支付单 → 通知 trade。
func (l *HandleWxPayNotifyLogic) HandleWxPayNotify(r *http.Request) (resp string, err error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()

	// 1.解析回调数据（Mock 简化，真实场景先验签再解密 resource）
	var data wxNotifyBody
	if err := json.Unmarshal(body, &data); err != nil {
		return "FAIL", err
	}
	if data.EventType != "" && data.EventType != "TRANSACTION.SUCCESS" {
		// 非支付成功通知，忽略
		return "success", nil
	}

	// 2.解析交易单号
	var tradingOrderNo int64
	if data.OutTradeNo != "" {
		_ = json.Unmarshal([]byte(`"`+data.OutTradeNo+`"`), &tradingOrderNo) // 兼容数字字符串
		// 直接解析为数字
		if n, e := parseInt64(data.OutTradeNo); e == nil {
			tradingOrderNo = n
		}
	}

	// 3.解析支付时间
	successTime := time.Now()
	if data.SuccessTime != "" {
		if t, e := time.Parse(time.RFC3339, data.SuccessTime); e == nil {
			successTime = t
		}
	}

	// 4.校验通知数据 + 幂等 + 金额
	payOrder, err := l.checkNotifyData(tradingOrderNo, data.Amount, successTime)
	if err != nil {
		return "FAIL", err
	}
	if payOrder == nil {
		// 重复通知或无需处理
		return "success", nil
	}

	// 5.通知 trade 处理支付成功（zRPC 同步，替代 Java 的 MQ）
	if _, err := l.svcCtx.TradeRpc.HandlePaySuccess(l.ctx, &tradeservice.HandlePaySuccessReq{
		BizOrderId:  payOrder.BizOrderNo,
		PayOrderNo:  payOrder.PayOrderNo,
		PayChannel:  payOrder.PayChannelCode,
		SuccessTime: successTime.Unix(),
	}); err != nil {
		l.Errorf("通知 trade 支付成功失败: %v", err)
		return "FAIL", err
	}

	return "success", nil
}

// checkNotifyData 校验通知数据 + 幂等处理，返回需要通知的支付单（nil 表示重复/无需处理）。
func (l *HandleWxPayNotifyLogic) checkNotifyData(tradingOrderNo, amount int64, successTime time.Time) (*model.PayOrder, error) {
	if tradingOrderNo == 0 || amount == 0 {
		return nil, errcodeNew("回调参数不合法")
	}
	// 1.查询支付单
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByPayOrderNo(l.ctx, tradingOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			l.Errorf("支付单 %d 不存在", tradingOrderNo)
			return nil, nil
		}
		return nil, err
	}
	// 2.幂等：已支付/已关闭
	if payOrder.Status == PayStatusTradeSuccess || payOrder.Status == PayStatusTradeClosed {
		return nil, nil
	}
	// 3.金额校验
	if payOrder.Amount != amount {
		return nil, errcodeNew("微信通知的金额有误")
	}
	// 4.标记支付成功（乐观锁幂等）
	success, err := l.svcCtx.PayOrderModel.MarkPaySuccess(l.ctx, payOrder.Id, successTime)
	if err != nil {
		return nil, err
	}
	if !success {
		// 重复通知
		return nil, nil
	}
	return payOrder, nil
}
