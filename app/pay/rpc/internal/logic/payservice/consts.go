package payservicelogic

import (
	"fmt"

	"tianji/pkg/errcode"
)

// 支付状态（对齐 Java PayStatus）
const (
	PayStatusNotCommit    = 0 // 未提交
	PayStatusWaitBuyerPay = 1 // 待支付
	PayStatusTradeClosed  = 2 // 已关闭
	PayStatusTradeSuccess = 3 // 支付成功
)

// 退款单状态（对齐 Java RefundStatus）
const (
	RefundStatusNotCommit = 0 // 未提交
	RefundStatusRunning   = 1 // 退款中
	RefundStatusFailed    = 2 // 退款失败
	RefundStatusSuccess   = 3 // 退款成功
)

// 退款结果状态（对齐 Java RefundResultDTO）
const (
	RefundResultRunning = 1 // 退款中
	RefundResultFailed  = 2 // 退款失败
	RefundResultSuccess = 3 // 退款成功
)

// errcodeNew 创建业务错误。
func errcodeNew(msg string) error {
	return errcode.New(msg)
}

// mockQrCodeUrl 生成 Mock 支付二维码链接（无真实第三方 SDK）。
// 真实场景替换为微信/支付宝 SDK 的 prepay 结果。
func mockQrCodeUrl(payOrderNo, amount int64) string {
	return fmt.Sprintf("mock://pay/qrcode?payOrderNo=%d&amount=%d", payOrderNo, amount)
}
