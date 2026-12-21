package logic

import (
	"context"
	"encoding/json"
	"time"

	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

// ProcessOrderTimeout 关闭超时未支付订单（对齐 Java OrderTimeoutJob）。
// 每轮批量查询超时订单，乐观锁关闭订单，并退还其占用的优惠券。
func ProcessOrderTimeout(ctx context.Context, svcCtx *svc.ServiceContext) error {
	timeoutMin := svcCtx.Config.Trade.OrderTimeoutMinutes
	if timeoutMin <= 0 {
		timeoutMin = 30
	}
	batchSize := svcCtx.Config.Trade.OrderTimeoutBatchSize
	if batchSize <= 0 {
		batchSize = 50
	}
	expireBefore := time.Now().Add(-time.Duration(timeoutMin) * time.Minute).Format("2006-01-02 15:04:05")

	orders, err := svcCtx.OrderModel.ListExpiredNoPayOrders(ctx, expireBefore, int64(batchSize))
	if err != nil {
		return err
	}
	for _, order := range orders {
		// 乐观锁关闭：仅当仍为待支付时更新，避免与支付回调并发冲突
		closed, err := svcCtx.OrderModel.UpdateStatus(ctx, order.Id, OrderStatusClosed, OrderStatusNoPay, "订单超时自动关闭")
		if err != nil {
			logx.WithContext(ctx).Errorf("超时关闭订单失败 orderId=%d err=%v", order.Id, err)
			continue
		}
		if !closed {
			continue
		}
		// 同步关闭明细状态
		if err := svcCtx.OrderDetailModel.UpdateStatusByOrderId(ctx, order.Id, OrderStatusClosed); err != nil {
			logx.WithContext(ctx).Errorf("关闭超时订单明细失败 orderId=%d err=%v", order.Id, err)
		}
		// 退还订单占用的优惠券
		if order.CouponIds.Valid && order.CouponIds.String != "" {
			var couponIds []int64
			if json.Unmarshal([]byte(order.CouponIds.String), &couponIds) == nil && len(couponIds) > 0 {
				if _, err := svcCtx.PromotionRpc.RefundCoupon(ctx, &promotionservice.RefundCouponReq{CouponIds: couponIds}); err != nil {
					logx.WithContext(ctx).Errorf("超时订单退还优惠券失败 orderId=%d err=%v", order.Id, err)
				}
			}
		}
	}
	// 若本轮满批，投递下一轮任务继续处理（Asynq 自调度，避免单次漏单）
	if len(orders) >= batchSize {
		EnqueueOrderTimeout(ctx, svcCtx)
	}
	return nil
}
