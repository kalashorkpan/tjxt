// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyOrderPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyOrderPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyOrderPageLogic {
	return &QueryMyOrderPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMyOrderPageLogic) QueryMyOrderPage(req *types.OrderPageQuery) (resp *types.OrderPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
