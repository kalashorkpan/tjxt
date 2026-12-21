package logic

import (
	"database/sql"
	"fmt"
	"time"

	"tianji/app/promotion/model"
)

// nowTime 返回当前时间。
func nowTime() time.Time {
	return time.Now()
}

// sqlNullTime 将 time.Time 转为 sql.NullTime。
func sqlNullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}

// 用户券状态（对齐 Java UserCouponStatus）
const (
	UserCouponStatusUnused  = 1 // 未使用
	UserCouponStatusUsed    = 2 // 已使用
	UserCouponStatusExpired = 3 // 已过期
)

// 折扣类型（对齐 Java DiscountType）
const (
	DiscountTypePerPrice    = 1 // 每满减
	DiscountTypeRate        = 2 // 折扣
	DiscountTypeNoThreshold = 3 // 无门槛
	DiscountTypePrice       = 4 // 满减
)

// 优惠券发放状态（对齐 Java CouponStatus）
const (
	CouponStatusDraft  = 1 // 待发放
	CouponStatusIssued = 2 // 发放中
	CouponStatusPause  = 3 // 暂停发放
	CouponStatusEnd    = 4 // 已结束
)

// Discount 优惠券折扣功能接口。
type Discount interface {
	CanUse(totalAmount int64, coupon *model.UserCouponView) bool
	CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64
	GetRule(coupon *model.UserCouponView) string
}

// getDiscount 根据折扣类型返回对应的策略。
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

// scaleToStr 金额（分）转元字符串。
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

type rateDiscount struct{}

func (rateDiscount) CanUse(totalAmount int64, coupon *model.UserCouponView) bool {
	return totalAmount >= coupon.ThresholdAmount
}
func (rateDiscount) CalculateDiscount(totalAmount int64, coupon *model.UserCouponView) int64 {
	discount := totalAmount * (100 - coupon.DiscountValue) / 100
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
