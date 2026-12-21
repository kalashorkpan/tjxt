package tradeservicelogic

import (
	"context"
	"time"

	"tianji/app/trade/model"
	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"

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

	// 5.通知报名成功（生成学习课表）：阶段2通过 learning RPC 完成，此处留待联调

	return &trade.HandlePaySuccessResp{Success: true}, nil
}
