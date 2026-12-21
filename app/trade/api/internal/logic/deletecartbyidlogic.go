// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCartByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCartByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCartByIdLogic {
	return &DeleteCartByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteCartById 删除指定的购物车条目（对齐 Java CartServiceImpl.deleteCartById）。
func (l *DeleteCartByIdLogic) DeleteCartById(idStr string) error {
	userId := authctx.UserID(l.ctx)

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}

	return l.svcCtx.CartModel.DeleteByIds(l.ctx, userId, []int64{id})
}
