// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCartByIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCartByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCartByIdsLogic {
	return &DeleteCartByIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteCartByIds 批量删除购物车条目（对齐 Java CartServiceImpl.deleteCartByIds）。
func (l *DeleteCartByIdsLogic) DeleteCartByIds(req *types.CartsDeleteDTO) error {
	userId := authctx.UserID(l.ctx)

	if len(req.Ids) == 0 {
		return errcode.ErrParamIllegal
	}

	return l.svcCtx.CartModel.DeleteByIds(l.ctx, userId, req.Ids)
}
