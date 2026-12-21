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
