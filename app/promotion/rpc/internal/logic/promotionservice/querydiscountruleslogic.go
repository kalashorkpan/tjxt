package promotionservicelogic

import (
	"context"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDiscountRulesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryDiscountRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountRulesLogic {
	return &QueryDiscountRulesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryDiscountRules 查询优惠规则（对齐 Java UserCouponServiceImpl.queryDiscountRules）。
func (l *QueryDiscountRulesLogic) QueryDiscountRules(in *promotion.QueryDiscountRulesReq) (*promotion.QueryDiscountRulesResp, error) {
	// 1. 查询优惠券信息（已使用的券，用于订单展示规则）
	coupons, err := l.svcCtx.UserCouponModel.QueryCouponByUserCouponIds(l.ctx, in.GetUserCouponIds(), UserCouponStatusUsed)
	if err != nil {
		return nil, err
	}
	if len(coupons) == 0 {
		return &promotion.QueryDiscountRulesResp{}, nil
	}

	// 2. 转换规则描述
	rules := make([]string, 0, len(coupons))
	for _, c := range coupons {
		d := getDiscount(c.DiscountType)
		if d != nil {
			rules = append(rules, d.GetRule(c))
		}
	}

	return &promotion.QueryDiscountRulesResp{Rules: rules}, nil
}
