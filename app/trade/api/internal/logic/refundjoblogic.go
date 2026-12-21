// 退款定时任务：轮询「同意退款」的申请，调用 pay 执行退款，处理结果。
// 对齐 Java RefundJobHandler + RefundApplyServiceImpl.sendRefundRequest/handleRefundResult。
package logic

import (
	"context"
	"encoding/json"

	"tianji/app/learning/rpc/client/learningservice"
	"tianji/app/pay/rpc/client/payservice"
	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// RefundResultStatus 退款结果状态（对齐 Java RefundResultDTO）。
const (
	RefundResultRunning = 1 // 退款中
	RefundResultFailed  = 2 // 退款失败
	RefundResultOK      = 3 // 退款成功
)

// ProcessAgreedRefunds 处理「同意退款」状态的退款申请（每次最多处理 batchSize 条）。
func ProcessAgreedRefunds(ctx context.Context, svcCtx *svc.ServiceContext, batchSize int) error {
	logger := logx.WithContext(ctx)

	// 1.分页查询同意退款的申请（status=3）
	applies, err := svcCtx.RefundApplyModel.ListByStatus(ctx, RefundStatusAgree, 0, int64(batchSize))
	if err != nil {
		return err
	}
	if len(applies) == 0 {
		return nil
	}

	// 2.逐条处理
	for _, apply := range applies {
		if err := processOneRefund(ctx, svcCtx, apply); err != nil {
			// 单条失败不阻断其余处理（记日志）
			logger.Errorf("处理退款申请失败，refundApplyId=%d err=%v", apply.Id, err)
		}
	}
	return nil
}

// processOneRefund 处理单条退款申请：调 pay 退款 + 处理结果。
func processOneRefund(ctx context.Context, svcCtx *svc.ServiceContext, apply *model.RefundApply) error {
	// 1.组织退款请求参数
	result, err := svcCtx.PayRpc.ApplyRefund(ctx, &payservice.ApplyRefundReq{
		BizOrderNo:       apply.OrderId,
		BizRefundOrderNo: apply.Id,
		RefundAmount:     apply.RefundAmount,
	})
	if err != nil {
		return err
	}

	// 2.处理退款结果
	return handleRefundResult(ctx, svcCtx, apply, result)
}

// handleRefundResult 处理退款结果：更新退款状态，退款成功则通知 learning 删课表。
func handleRefundResult(ctx context.Context, svcCtx *svc.ServiceContext, apply *model.RefundApply, result *payservice.ApplyRefundResp) error {
	logger := logx.WithContext(ctx)

	// 退款中：结果未知，暂不处理（定时任务下次再查）
	if result.GetStatus() == RefundResultRunning {
		return nil
	}

	if result.GetStatus() == RefundResultOK {
		// 退款成功：更新状态 + 通知 learning 删课表
		if err := svcCtx.RefundApplyModel.UpdateRefundResult(ctx, apply.Id, RefundStatusSuccess, result.GetRefundOrderNo(), result.GetRefundChannel(), "", "退款成功"); err != nil {
			return err
		}
		// 更新明细退款状态
		if err := svcCtx.OrderDetailModel.UpdateRefundStatusById(ctx, apply.OrderDetailId, RefundStatusSuccess); err != nil {
			return err
		}
		// 通知 learning 删除课表（退款成功，取消用户报名的课程）
		if err := notifyLearningDeleteLesson(ctx, svcCtx, apply); err != nil {
			// 删课表失败不阻断（记日志降级）
			logger.Errorf("通知 learning 删除课表失败，refundApplyId=%d err=%v", apply.Id, err)
		}
		// 退还优惠券（退款成功，退还订单使用的优惠券）
		if err := refundCouponForOrder(ctx, svcCtx, apply); err != nil {
			logger.Errorf("退还优惠券失败，refundApplyId=%d err=%v", apply.Id, err)
		}
	} else {
		// 退款失败
		if err := svcCtx.RefundApplyModel.UpdateRefundResult(ctx, apply.Id, RefundStatusFailed, 0, "", result.GetMsg(), "退款失败"); err != nil {
			return err
		}
		if err := svcCtx.OrderDetailModel.UpdateRefundStatusById(ctx, apply.OrderDetailId, RefundStatusFailed); err != nil {
			return err
		}
	}
	return nil
}

// notifyLearningDeleteLesson 通知 learning 删除课表（退款成功，取消报名课程）。
// 优先发 RabbitMQ；MQ 不可用时降级为 zRPC 同步调用。
func notifyLearningDeleteLesson(ctx context.Context, svcCtx *svc.ServiceContext, apply *model.RefundApply) error {
	// 查询订单明细，获取课程 id
	detail, err := svcCtx.OrderDetailModel.FindOne(ctx, apply.OrderDetailId)
	if err != nil {
		return err
	}
	// 1.优先发 MQ
	if pubErr := publishLessonDelete(ctx, svcCtx, apply.UserId, detail.CourseId); pubErr == nil {
		return nil
	} else {
		logx.WithContext(ctx).Errorf("退款退课事件投递 MQ 失败，降级 RPC: %v", pubErr)
	}
	// 2.降级：zRPC 同步调用
	_, err = svcCtx.LearningRpc.DeleteCourseFromLesson(ctx, &learningservice.DeleteCourseFromLessonReq{
		UserId:   apply.UserId,
		CourseId: detail.CourseId,
	})
	return err
}

// refundCouponForOrder 退还订单使用的优惠券（退款成功）。
func refundCouponForOrder(ctx context.Context, svcCtx *svc.ServiceContext, apply *model.RefundApply) error {
	// 查询订单，获取优惠券 id
	order, err := svcCtx.OrderModel.FindOne(ctx, apply.OrderId)
	if err != nil {
		return err
	}
	if !order.CouponIds.Valid || order.CouponIds.String == "" {
		return nil // 订单未使用优惠券
	}

	// 反序列化 JSON 数组
	var couponIds []int64
	if err := json.Unmarshal([]byte(order.CouponIds.String), &couponIds); err != nil {
		return err
	}
	if len(couponIds) == 0 {
		return nil
	}

	_, err = svcCtx.PromotionRpc.RefundCoupon(ctx, &promotionservice.RefundCouponReq{
		CouponIds: couponIds,
	})
	return err
}
