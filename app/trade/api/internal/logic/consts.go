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
