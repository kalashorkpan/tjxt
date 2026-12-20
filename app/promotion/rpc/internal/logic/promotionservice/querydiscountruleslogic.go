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

// 查询优惠规则
func (l *QueryDiscountRulesLogic) QueryDiscountRules(in *promotion.EmptyReq) (*promotion.QueryDiscountRulesResp, error) {
	// todo: add your logic here and delete this line

	return &promotion.QueryDiscountRulesResp{}, nil
}
