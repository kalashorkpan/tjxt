package tradeservicelogic

import (
	"context"
	"encoding/json"
	"time"

	"tianji/app/learning/rpc/client/learningservice"
	"tianji/app/trade/model"
	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"
	"tianji/pkg/mqx"

	"github.com/zeromicro/go-zero/core/logx"
)

type HandlePaySuccessLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewHandlePaySuccessLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandlePaySuccessLogic {
	return &HandlePaySuccessLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 处理支付成功：更新订单状态 + 明细状态（对齐 Java OrderServiceImpl.handlePaySuccess）。
// 报名成功通知 learning 生成学习课表，此处通过后续阶段2的 learning RPC 链路完成。
func (l *HandlePaySuccessLogic) HandlePaySuccess(in *trade.HandlePaySuccessReq) (*trade.HandlePaySuccessResp, error) {
	orderId := in.GetBizOrderId()
	// 1.查询订单
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, orderId)
	if err != nil {
		if err == model.ErrNotFound {
			return &trade.HandlePaySuccessResp{Success: false}, nil
		}
		return nil, err
	}

	// 2.幂等：已支付则直接返回成功
	if order.Status == 2 {
		return &trade.HandlePaySuccessResp{Success: true}, nil
	}

	// 3.更新订单状态为已支付
	successTime := time.Unix(in.GetSuccessTime(), 0)
	if err := l.svcCtx.OrderModel.MarkPaySuccess(l.ctx, orderId, in.GetPayChannel(), in.GetPayOrderNo(), successTime); err != nil {
		return nil, err
	}

	// 4.更新明细状态为已支付
	if err := l.svcCtx.OrderDetailModel.MarkSuccessByOrderId(l.ctx, orderId, in.GetPayChannel()); err != nil {
		return nil, err
	}

	// 5.通知报名成功（生成学习课表）：调用 learning.AddUserLessons
	//    对齐 Java LessonChangeListener.listenLessonPay -> addUserLessons
	if err := l.notifyLearning(order); err != nil {
		// 报名通知失败不阻断支付回调（降级记日志，避免课表生成失败导致支付回调重试）
		l.Logger.Errorf("通知 learning 生成课表失败，orderId=%d userId=%d err=%v", orderId, order.UserId, err)
	}

	return &trade.HandlePaySuccessResp{Success: true}, nil
}

// notifyLearning 通知 learning 服务生成学习课表。
// 优先发 RabbitMQ 异步解耦；MQ 不可用/发布失败时降级为 zRPC 同步调用，保证报名不丢。
func (l *HandlePaySuccessLogic) notifyLearning(order *model.Order) error {
	courseIds, err := l.svcCtx.OrderDetailModel.ListCourseIdsByOrderId(l.ctx, order.Id)
	if err != nil {
		return err
	}
	if len(courseIds) == 0 {
		l.Logger.Infof("订单 %d 无课程明细，跳过报名通知", order.Id)
		return nil
	}

	// 1.优先发 MQ
	if l.svcCtx.MqPublisher != nil {
		body, mErr := json.Marshal(map[string]interface{}{
			"userId":    order.UserId,
			"courseIds": courseIds,
		})
		if mErr == nil {
			if pErr := l.svcCtx.MqPublisher.Publish(l.ctx, mqx.RoutingLessonEnroll, body); pErr == nil {
				l.Logger.Infof("订单 %d 报名事件已投递 MQ", order.Id)
				return nil
			} else {
				l.Logger.Errorf("订单 %d 报名事件投递 MQ 失败，降级 RPC: %v", order.Id, pErr)
			}
		}
	}

	// 2.降级：zRPC 同步调用
	_, err = l.svcCtx.LearningRpc.AddUserLessons(l.ctx, &learningservice.AddUserLessonsReq{
		UserId:    order.UserId,
		CourseIds: courseIds,
	})
	return err
}
