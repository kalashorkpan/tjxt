package logic

import (
	"strconv"

	"tianji/pkg/errcode"
)

// 支付状态（对齐 Java PayStatus）
const (
	PayStatusNotCommit    = 0 // 未提交
	PayStatusWaitBuyerPay = 1 // 待支付
	PayStatusTradeClosed  = 2 // 已关闭
	PayStatusTradeSuccess = 3 // 支付成功
)

// PayResultStatus 支付结果状态（对齐 PayResultDTO）
const (
	PayResultPaying  = 1 // 支付中
	PayResultFailed  = 2 // 支付失败
	PayResultSuccess = 3 // 支付成功
)

// 退款单状态（对齐 Java RefundStatus）
const (
	RefundStatusNotCommit = 0 // 未提交
	RefundStatusRunning   = 1 // 退款中
	RefundStatusFailed    = 2 // 退款失败
	RefundStatusSuccess   = 3 // 退款成功
)

// byteOf bool 转 byte（对齐 is_split bit 字段）。
func byteOf(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// mockRefundChannel 根据支付渠道返回 Mock 退款渠道（原路退回）。
func mockRefundChannel(payChannelCode string) string {
	if payChannelCode == "aliPay" {
		return "ALIPAYACCOUNT"
	}
	return "ORIGINAL"
}

// errcodeNew 创建业务错误。
func errcodeNew(msg string) error {
	return errcode.New(msg)
}

// parseInt64 解析字符串为 int64。
func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// parseFloat 解析字符串为 float64。
func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// int64ToStr int64 转字符串。
func int64ToStr(v int64) string {
	return strconv.FormatInt(v, 10)
}
