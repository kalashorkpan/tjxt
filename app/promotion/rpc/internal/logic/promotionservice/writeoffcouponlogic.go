package promotionservicelogic

import (
	"context"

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

// 核销优惠券
func (l *WriteOffCouponLogic) WriteOffCoupon(in *promotion.WriteOffCouponReq) (*promotion.WriteOffCouponResp, error) {
	// todo: add your logic here and delete this line

	return &promotion.WriteOffCouponResp{}, nil
}
