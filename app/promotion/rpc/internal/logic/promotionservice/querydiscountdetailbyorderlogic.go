package promotionservicelogic

import (
	"context"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDiscountDetailByOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryDiscountDetailByOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountDetailByOrderLogic {
	return &QueryDiscountDetailByOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据订单查询优惠明细
func (l *QueryDiscountDetailByOrderLogic) QueryDiscountDetailByOrder(in *promotion.QueryDiscountDetailByOrderReq) (*promotion.QueryDiscountDetailByOrderResp, error) {
	// todo: add your logic here and delete this line

	return &promotion.QueryDiscountDetailByOrderResp{}, nil
}
