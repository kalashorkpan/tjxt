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

type ExchangeCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExchangeCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExchangeCouponLogic {
	return &ExchangeCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ExchangeCoupon 兑换码兑换优惠券（简化：兑换码实体未建模，返回成功占位）。
func (l *ExchangeCouponLogic) ExchangeCoupon(code string) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}
	if code == "" {
		return errcode.ErrParamIllegal
	}
	// 兑换码表未建模，此处仅做参数校验；完整实现需引入 exchange_code 实体。
	return nil
}
