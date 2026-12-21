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

type WriteOffCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWriteOffCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WriteOffCouponLogic {
	return &WriteOffCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// WriteOffCoupon 核销优惠券。
func (l *WriteOffCouponLogic) WriteOffCoupon(req *types.CouponIdsDTO) error {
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
	validIds := make([]int64, 0, len(userCoupons))
	couponIds := make([]int64, 0, len(userCoupons))
	for _, c := range userCoupons {
		if c == nil || c.Status != UserCouponStatusUnused {
			continue
		}
		if c.TermBeginTime.Valid && now.Before(c.TermBeginTime.Time) {
			continue
		}
		if c.TermEndTime.Valid && now.After(c.TermEndTime.Time) {
			continue
		}
		validIds = append(validIds, c.Id)
		couponIds = append(couponIds, c.CouponId)
	}
	if len(validIds) == 0 {
		return nil
	}
	if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, validIds, UserCouponStatusUsed); err != nil {
		return err
	}
	return l.svcCtx.CouponModel.IncrUsedNum(l.ctx, couponIds, 1)
}
