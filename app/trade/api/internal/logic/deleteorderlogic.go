// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
)

type DeleteOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteOrderLogic {
	return &DeleteOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteOrder 删除订单（仅本人订单可删）。
func (l *DeleteOrderLogic) DeleteOrder(idStr string) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}
	orderId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, orderId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	if order.UserId != userId {
		return errcode.New("不能删除他人订单")
	}
	return l.svcCtx.OrderModel.Delete(l.ctx, orderId)
}
