// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefundCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefundCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundCouponLogic {
	return &RefundCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RefundCoupon 退还优惠券。
func (l *RefundCouponLogic) RefundCoupon(req *types.CouponIdsDTO) error {
	userCouponIds := req.CouponIds
	if len(userCouponIds) == 0 {
		return nil
	}
	userCoupons, err := l.svcCtx.UserCouponModel.FindByIds(l.ctx, userCouponIds)
	if err != nil {
		return err
	}
	if len(userCoupons) == 0 {
		return nil
	}
	now := time.Now()
	expiredIds := make([]int64, 0)
	unusedIds := make([]int64, 0)
	couponIds := make([]int64, 0, len(userCoupons))
	for _, c := range userCoupons {
		if c == nil || c.Status != UserCouponStatusUsed {
			continue
		}
		couponIds = append(couponIds, c.CouponId)
		if c.TermEndTime.Valid && now.After(c.TermEndTime.Time) {
			expiredIds = append(expiredIds, c.Id)
		} else {
			unusedIds = append(unusedIds, c.Id)
		}
	}
	if len(expiredIds) > 0 {
		if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, expiredIds, UserCouponStatusExpired); err != nil {
			return err
		}
	}
	if len(unusedIds) > 0 {
		if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, unusedIds, UserCouponStatusUnused); err != nil {
			return err
		}
	}
	if len(couponIds) > 0 {
		if err := l.svcCtx.CouponModel.IncrUsedNum(l.ctx, couponIds, -1); err != nil {
			return err
		}
	}
	return nil
}
