package promotionservicelogic

import (
	"context"
	"time"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefundCouponLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRefundCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundCouponLogic {
	return &RefundCouponLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RefundCoupon 退还优惠券（对齐 Java UserCouponServiceImpl.refundCoupon）。
func (l *RefundCouponLogic) RefundCoupon(in *promotion.RefundCouponReq) (*promotion.RefundCouponResp, error) {
	userCouponIds := in.GetCouponIds()
	if len(userCouponIds) == 0 {
		return &promotion.RefundCouponResp{}, nil
	}

	// 1. 查询用户券
	userCoupons, err := l.svcCtx.UserCouponModel.FindByIds(l.ctx, userCouponIds)
	if err != nil {
		return nil, err
	}
	if len(userCoupons) == 0 {
		return &promotion.RefundCouponResp{}, nil
	}

	// 2. 过滤已使用的券，按有效期分组：过期→已过期，未过期→未使用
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

	// 3. 修改状态（分组更新）
	if len(expiredIds) > 0 {
		if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, expiredIds, UserCouponStatusExpired); err != nil {
			return nil, err
		}
	}
	if len(unusedIds) > 0 {
		if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, unusedIds, UserCouponStatusUnused); err != nil {
			return nil, err
		}
	}

	// 4. 更新已使用数量 -1
	if len(couponIds) > 0 {
		if err := l.svcCtx.CouponModel.IncrUsedNum(l.ctx, couponIds, -1); err != nil {
			return nil, err
		}
	}

	return &promotion.RefundCouponResp{}, nil
}
