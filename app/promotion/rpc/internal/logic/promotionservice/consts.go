package promotionservicelogic

import "time"

// now 返回当前时间。
func now() time.Time {
	return time.Now()
}

// 用户券状态（对齐 Java UserCouponStatus）
const (
	UserCouponStatusUnused  = 1 // 未使用
	UserCouponStatusUsed    = 2 // 已使用
	UserCouponStatusExpired = 3 // 已过期
)
