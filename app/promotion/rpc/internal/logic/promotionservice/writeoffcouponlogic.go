package promotionservicelogic

import (
	"context"
	"time"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type WriteOffCouponLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewWriteOffCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WriteOffCouponLogic {
	return &WriteOffCouponLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// WriteOffCoupon 核销优惠券（对齐 Java UserCouponServiceImpl.writeOffCoupon）。
func (l *WriteOffCouponLogic) WriteOffCoupon(in *promotion.WriteOffCouponReq) (*promotion.WriteOffCouponResp, error) {
	userCouponIds := in.GetCouponIds()
	if len(userCouponIds) == 0 {
		return &promotion.WriteOffCouponResp{}, nil
	}

	// 1. 查询用户券
	userCoupons, err := l.svcCtx.UserCouponModel.FindByIds(l.ctx, userCouponIds)
	if err != nil {
		return nil, err
	}
	if len(userCoupons) == 0 {
		return &promotion.WriteOffCouponResp{}, nil
	}

	// 2. 过滤有效券：状态未使用 + 在有效期内
	now := time.Now()
	validIds := make([]int64, 0, len(userCoupons))
	couponIds := make([]int64, 0, len(userCoupons))
	for _, c := range userCoupons {
		if c == nil || c.Status != UserCouponStatusUnused {
			continue
		}
		// 有效期校验：未到开始时间或已过结束时间则跳过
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
		return &promotion.WriteOffCouponResp{}, nil
	}

	// 3. 核销：状态置为已使用
	if err := l.svcCtx.UserCouponModel.UpdateStatusByIds(l.ctx, validIds, UserCouponStatusUsed); err != nil {
		return nil, err
	}

	// 4. 更新已使用数量 +1
	if err := l.svcCtx.CouponModel.IncrUsedNum(l.ctx, couponIds, 1); err != nil {
		return nil, err
	}

	return &promotion.WriteOffCouponResp{}, nil
}
