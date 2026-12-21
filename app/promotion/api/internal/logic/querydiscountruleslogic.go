// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDiscountRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDiscountRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountRulesLogic {
	return &QueryDiscountRulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryDiscountRules 查询已使用优惠券的规则描述。
func (l *QueryDiscountRulesLogic) QueryDiscountRules() (resp []string, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	// 查询已使用的用户券
	used, err := l.svcCtx.UserCouponModel.FindByUserPage(l.ctx, userId, UserCouponStatusUsed, 0, 100)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(used))
	for _, uc := range used {
		ids = append(ids, uc.Id)
	}
	coupons, err := l.svcCtx.UserCouponModel.QueryCouponByUserCouponIds(l.ctx, ids, UserCouponStatusUsed)
	if err != nil {
		return nil, err
	}
	resp = make([]string, 0, len(coupons))
	for _, c := range coupons {
		d := getDiscount(c.DiscountType)
		if d != nil {
			resp = append(resp, d.GetRule(c))
		}
	}
	return resp, nil
}
