// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"
	"time"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReceiveCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReceiveCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReceiveCouponLogic {
	return &ReceiveCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ReceiveCoupon 领取优惠券。
func (l *ReceiveCouponLogic) ReceiveCoupon(couponIdStr string) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}
	couponId, err := strconv.ParseInt(couponIdStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	coupon, err := l.svcCtx.CouponModel.FindOne(l.ctx, couponId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("优惠券不存在")
		}
		return err
	}
	// 发放中才可领取
	if coupon.Status != CouponStatusIssued {
		return errcode.New("优惠券未在发放中")
	}
	// 每人限领校验
	existing, err := l.svcCtx.UserCouponModel.FindByUserAndCouponId(l.ctx, userId, couponId)
	if err != nil {
		return err
	}
	if coupon.UserLimit > 0 && int64(len(existing)) >= coupon.UserLimit {
		return errcode.New("已达每人限领数量")
	}
	// 有效期
	var termBegin, termEnd time.Time
	hasTerm := false
	if coupon.TermBeginTime.Valid {
		termBegin = coupon.TermBeginTime.Time
		hasTerm = true
	}
	if coupon.TermEndTime.Valid {
		termEnd = coupon.TermEndTime.Time
		hasTerm = true
	}
	if !hasTerm && coupon.TermDays > 0 {
		termBegin = time.Now()
		termEnd = termBegin.Add(time.Duration(coupon.TermDays) * 24 * time.Hour)
		hasTerm = true
	}
	uc := &model.UserCoupon{
		Id:       snowflake.Next(),
		UserId:   userId,
		CouponId: couponId,
		Status:   UserCouponStatusUnused,
	}
	if hasTerm {
		uc.TermBeginTime = sqlNullTime(termBegin)
		uc.TermEndTime = sqlNullTime(termEnd)
	}
	if _, err := l.svcCtx.UserCouponModel.Insert(l.ctx, uc); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
