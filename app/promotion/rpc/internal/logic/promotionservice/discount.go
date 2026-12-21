package promotionservicelogic

import (
	"fmt"

	"tianji/app/promotion/model"
)

// 折扣类型（对齐 Java DiscountType）
const (
	DiscountTypePerPrice    = 1 // 每满减
	DiscountTypeRate        = 2 // 折扣
	DiscountTypeNoThreshold = 3 // 无门槛
	DiscountTypePrice       = 4 // 满减
)

// Discount 优惠券折扣功能接口（对齐 Java Discount）。
type Discount interface {
	// CanUse 判断当前价格是否满足优惠券使用限制
	CanUse(totalAmount int64, coupon *model.UserCouponView) bool
	// CalculateDiscount 计算折扣金额（单位分）
	CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64
	// GetRule 返回规则描述信息
	GetRule(coupon *model.UserCouponView) string
}

// getDiscount 根据折扣类型返回对应的策略（对齐 Java DiscountStrategy）。
func getDiscount(discountType int64) Discount {
	switch discountType {
	case DiscountTypeNoThreshold:
		return noThresholdDiscount{}
	case DiscountTypePerPrice:
		return perPriceDiscount{}
	case DiscountTypeRate:
		return rateDiscount{}
	case DiscountTypePrice:
		return priceDiscount{}
	default:
		return nil
	}
}

// scaleToStr 金额（分）转元字符串，保留 scale 位小数。
func scaleToStr(amount int64, scale int) string {
	switch scale {
	case 1:
		return fmt.Sprintf("%.1f", float64(amount)/100)
	case 2:
		return fmt.Sprintf("%.2f", float64(amount)/100)
	default:
		return fmt.Sprintf("%d", amount)
	}
}

// ---- 无门槛：抵 discountValue 元 ----

type noThresholdDiscount struct{}

func (noThresholdDiscount) CanUse(totalAmount int64, coupon *model.UserCouponView) bool {
	return totalAmount > coupon.DiscountValue
}

func (noThresholdDiscount) CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64 {
	return coupon.DiscountValue
}

func (noThresholdDiscount) GetRule(coupon *model.UserCouponView) string {
	return fmt.Sprintf("无门槛抵%s元", scaleToStr(coupon.DiscountValue, 2))
}

// ---- 满减：满 thresholdAmount 减 discountValue ----

type priceDiscount struct{}

func (priceDiscount) CanUse(totalAmount int64, coupon *model.UserCouponView) bool {
	return totalAmount >= coupon.ThresholdAmount
}

func (priceDiscount) CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64 {
	return coupon.DiscountValue
}

func (priceDiscount) GetRule(coupon *model.UserCouponView) string {
	return fmt.Sprintf("满%s减%s", scaleToStr(coupon.ThresholdAmount, 2), scaleToStr(coupon.DiscountValue, 2))
}

// ---- 每满减：每满 thresholdAmount 减 discountValue，上限 maxDiscountAmount ----

type perPriceDiscount struct{}

func (perPriceDiscount) CanUse(totalAmount int64, coupon *model.UserCouponView) bool {
	return totalAmount >= coupon.ThresholdAmount
}

func (perPriceDiscount) CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64 {
	var discount int64
	threshold := coupon.ThresholdAmount
	value := coupon.DiscountValue
	if threshold <= 0 {
		return 0
	}
	for totalAmount >= threshold {
		discount += value
		totalAmount -= threshold
	}
	// MaxDiscountAmount <= 0 表示无上限
	if coupon.MaxDiscountAmount > 0 && discount > coupon.MaxDiscountAmount {
		return coupon.MaxDiscountAmount
	}
	return discount
}

func (perPriceDiscount) GetRule(coupon *model.UserCouponView) string {
	return fmt.Sprintf("每满%s减%s，上限%s",
		scaleToStr(coupon.ThresholdAmount, 2),
		scaleToStr(coupon.DiscountValue, 2),
		scaleToStr(coupon.MaxDiscountAmount, 2))
}

// ---- 折扣：满 thresholdAmount 打 discountValue 折（存的是 80 表示 8 折），上限 maxDiscountAmount ----

type rateDiscount struct{}

func (rateDiscount) CanUse(totalAmount int64, coupon *model.UserCouponView) bool {
	return totalAmount >= coupon.ThresholdAmount
}

func (rateDiscount) CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64 {
	// 计算折扣，扩大 100 倍计算，向下取整，单位分
	discount := totalAmount * (100 - coupon.DiscountValue) / 100
	// MaxDiscountAmount <= 0 表示无上限
	if coupon.MaxDiscountAmount > 0 && discount > coupon.MaxDiscountAmount {
		return coupon.MaxDiscountAmount
	}
	return discount
}

func (rateDiscount) GetRule(coupon *model.UserCouponView) string {
	return fmt.Sprintf("满%s打%s折，上限%s元",
		scaleToStr(coupon.ThresholdAmount, 2),
		scaleToStr(coupon.DiscountValue, 1),
		scaleToStr(coupon.MaxDiscountAmount, 2))
}
