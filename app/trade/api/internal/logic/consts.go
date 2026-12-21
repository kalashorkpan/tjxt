package logic

import (
	"time"

	"tianji/pkg/snowflake"
)

// nowUnix 返回当前 unix 时间戳（秒）。
func nowUnix() int64 {
	return time.Now().Unix()
}

// nowTime 返回当前时间。
func nowTime() time.Time {
	return time.Now()
}

// snowflakeNext 生成雪花 id。
func snowflakeNext() int64 {
	return snowflake.Next()
}

// 订单状态（对齐 Java OrderStatus）
const (
	OrderStatusNoPay    = 1 // 待支付
	OrderStatusPayed    = 2 // 已支付
	OrderStatusClosed   = 3 // 已关闭
	OrderStatusFinished = 4 // 已完成
	OrderStatusEnrolled = 5 // 已报名（免费报名）
	OrderStatusRefunded = 6 // 申请退款
)

// 支付状态（对齐 Java PayStatus）
const (
	PayStatusNotCommit    = 0 // 未提交
	PayStatusWaitBuyerPay = 1 // 待支付
	PayStatusTradeClosed  = 2 // 已关闭
	PayStatusTradeSuccess = 3 // 支付成功
)

// 课程状态（对齐 Java CourseStatus）
const (
	CourseStatusDraft     = 1 // 待上架
	CourseStatusShelf     = 2 // 已上架
	CourseStatusDownShelf = 3 // 下架
	CourseStatusFinished  = 4 // 已完结
)

// 退款状态（对齐 Java RefundStatus）
const (
	RefundStatusUnApprove = 1 // 待审批
	RefundStatusCancel    = 2 // 学员取消退款
	RefundStatusAgree     = 3 // 同意退款
	RefundStatusReject    = 4 // 拒绝退款
	RefundStatusSuccess   = 5 // 退款成功
	RefundStatusFailed    = 6 // 退款失败
)

// refundStatusDesc 退款状态描述
var refundStatusDesc = map[int64]string{
	RefundStatusUnApprove: "待审批",
	RefundStatusCancel:    "学员取消退款",
	RefundStatusAgree:     "同意退款",
	RefundStatusReject:    "拒绝退款",
	RefundStatusSuccess:   "退款成功",
	RefundStatusFailed:    "退款失败",
}

// refundStatusProgress 退款状态进度名
var refundStatusProgress = map[int64]string{
	RefundStatusUnApprove: "提交退款申请",
	RefundStatusCancel:    "学员取消退款",
	RefundStatusAgree:     "退款审批",
	RefundStatusReject:    "退款审批",
	RefundStatusSuccess:   "退款成功",
	RefundStatusFailed:    "退款失败",
}

// orderStatusDesc 订单状态描述
var orderStatusDesc = map[int64]string{
	OrderStatusNoPay:    "待支付",
	OrderStatusPayed:    "已支付",
	OrderStatusClosed:   "已关闭",
	OrderStatusFinished: "已完成",
	OrderStatusEnrolled: "已报名",
	OrderStatusRefunded: "申请退款",
}

// orderStatusProgress 订单状态进度名
var orderStatusProgress = map[int64]string{
	OrderStatusNoPay:    "下单",
	OrderStatusPayed:    "付款",
	OrderStatusClosed:   "交易关闭",
	OrderStatusFinished: "交易完成",
	OrderStatusEnrolled: "免费报名",
	OrderStatusRefunded: "申请退款",
}
