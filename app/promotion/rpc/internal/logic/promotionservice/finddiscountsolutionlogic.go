package promotionservicelogic

import (
	"context"

	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindDiscountSolutionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFindDiscountSolutionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindDiscountSolutionLogic {
	return &FindDiscountSolutionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询可用优惠方案
func (l *FindDiscountSolutionLogic) FindDiscountSolution(in *promotion.FindDiscountSolutionReq) (*promotion.FindDiscountSolutionResp, error) {
	// todo: add your logic here and delete this line

	return &promotion.FindDiscountSolutionResp{}, nil
}
