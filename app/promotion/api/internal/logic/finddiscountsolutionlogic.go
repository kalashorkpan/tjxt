// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindDiscountSolutionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFindDiscountSolutionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindDiscountSolutionLogic {
	return &FindDiscountSolutionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FindDiscountSolutionLogic) FindDiscountSolution(req *types.OrderCourseListDTO) (resp []types.CouponDiscountDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
