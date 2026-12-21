// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type HandleWxPayRefundNotifyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleWxPayRefundNotifyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleWxPayRefundNotifyLogic {
	return &HandleWxPayRefundNotifyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// wxRefundNotifyBody 微信退款回调 body（Mock 渠道简化）。
type wxRefundNotifyBody struct {
	RefundOrderNo  int64  `json:"refund_order_no"`  // 退款单号
	RefundStatus   string `json:"refund_status"`    // 退款状态：SUCCESS/CLOSED/CHANGE/ABNORMAL
	ResultCode     string `json:"result_code"`      // 结果码
	ResultMsg      string `json:"result_msg"`       // 结果信息
	RefundChannel  string `json:"refund_channel"`   // 退款渠道
}

// HandleWxPayRefundNotify 处理微信退款回调（Mock 渠道：无验签，直接解析 body）。
func (l *HandleWxPayRefundNotifyLogic) HandleWxPayRefundNotify(r *http.Request) (resp string, err error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "FAIL", err
	}
	defer r.Body.Close()

	var data wxRefundNotifyBody
	if err := json.Unmarshal(body, &data); err != nil {
		return "FAIL", err
	}
	if data.RefundOrderNo == 0 {
		return "FAIL", errcodeNew("回调参数不合法")
	}

	// 1.查询退款单
	refundOrder, err := l.svcCtx.RefundOrderModel.FindOne(l.ctx, data.RefundOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			return "success", nil
		}
		return "FAIL", err
	}

	// 2.幂等：已退款成功/失败不再处理
	if refundOrder.Status == RefundStatusSuccess || refundOrder.Status == RefundStatusFailed {
		return "success", nil
	}

	// 3.更新退款结果
	var status int64
	if data.RefundStatus == "SUCCESS" {
		status = RefundStatusSuccess
	} else {
		status = RefundStatusFailed
	}
	if err := l.svcCtx.RefundOrderModel.UpdateRefundResult(l.ctx, refundOrder.Id, status, data.RefundChannel, data.ResultCode, data.ResultMsg); err != nil {
		return "FAIL", err
	}

	return "success", nil
}
