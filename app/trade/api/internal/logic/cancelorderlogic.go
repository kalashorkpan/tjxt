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

type CancelOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCancelOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelOrderLogic {
	return &CancelOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CancelOrder 取消订单（仅待支付订单可取消）。
func (l *CancelOrderLogic) CancelOrder(idStr string) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}
	orderId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	// 1.查询订单
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, orderId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("订单不存在")
		}
		return err
	}
	if order.UserId != userId {
		return errcode.New("订单不存在")
	}
	// 2.已关闭幂等
	if order.Status == OrderStatusClosed {
		return nil
	}
	// 3.仅待支付可取消
	if order.Status != OrderStatusNoPay {
		return errcode.New("订单已支付，无法取消")
	}
	// 4.更新状态
	if _, err := l.svcCtx.OrderModel.UpdateStatus(l.ctx, orderId, OrderStatusClosed, OrderStatusNoPay, "用户取消"); err != nil {
		return err
	}
	// 5.更新明细状态
	_ = l.svcCtx.OrderDetailModel.UpdateStatusByOrderId(l.ctx, orderId, OrderStatusClosed)
	return nil
}
