// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/promotion/api/internal/svc"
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

func (l *ExchangeCouponLogic) ExchangeCoupon() error {
	// todo: add your logic here and delete this line

	return nil
}
