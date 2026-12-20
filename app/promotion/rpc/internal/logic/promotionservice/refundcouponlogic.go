package promotionservicelogic

import (
	"context"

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

// 退还优惠券
func (l *RefundCouponLogic) RefundCoupon(in *promotion.RefundCouponReq) (*promotion.RefundCouponResp, error) {
	// todo: add your logic here and delete this line

	return &promotion.RefundCouponResp{}, nil
}
