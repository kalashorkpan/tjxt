package payservicelogic

import (
	"context"
	"database/sql"

	"tianji/app/pay/model"
	"tianji/app/pay/rpc/internal/svc"
	"tianji/app/pay/rpc/pay"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyRefundLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyRefundLogic {
	return &ApplyRefundLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ApplyRefund 申请退款，对齐 Java RefundOrderServiceImpl.applyRefund。
// Mock 渠道：无真实第三方 SDK，退款直接返回成功。
func (l *ApplyRefundLogic) ApplyRefund(in *pay.ApplyRefundReq) (*pay.ApplyRefundResp, error) {
	bizOrderNo := in.GetBizOrderNo()
	bizRefundOrderNo := in.GetBizRefundOrderNo()
	refundAmount := in.GetRefundAmount()

	// 1.幂等校验：查是否已有退款单
	oldRefundOrder, err := l.svcCtx.RefundOrderModel.FindByBizRefundOrderNo(l.ctx, bizRefundOrderNo)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}
	if oldRefundOrder != nil {
		// 已退款成功，不能重复退款
		if oldRefundOrder.Status == RefundStatusSuccess {
			return nil, errcodeNew("重复退款")
		}
		// 已退款失败
		if oldRefundOrder.Status == RefundStatusFailed {
			return nil, errcodeNew("退款失败")
		}
		// 退款中，直接返回进行中
		return &pay.ApplyRefundResp{
			Status:           RefundResultRunning,
			Msg:              "退款执行中",
			BizOrderId:       oldRefundOrder.BizOrderNo,
			BizRefundOrderId: oldRefundOrder.BizRefundOrderNo,
			RefundOrderNo:    oldRefundOrder.RefundOrderNo,
		}, nil
	}

	// 2.查询支付单，校验已支付
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, bizOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcodeNew("支付单不存在")
		}
		return nil, err
	}
	if payOrder.Status != PayStatusTradeSuccess {
		return nil, errcodeNew("订单尚未支付，无法退款")
	}

	// 3.首次退款：创建退款单（Mock 渠道直接退款成功）
	refundOrderNo := snowflake.Next()
	newRefundOrder := &model.RefundOrder{
		Id:               snowflake.Next(),
		BizOrderNo:       bizOrderNo,
		BizRefundOrderNo: bizRefundOrderNo,
		PayOrderNo:       payOrder.PayOrderNo,
		RefundOrderNo:    refundOrderNo,
		RefundAmount:     refundAmount,
		TotalAmount:      payOrder.Amount,
		IsSplit:          byteOf(refundAmount != payOrder.Amount),
		PayChannelCode:   payOrder.PayChannelCode,
		Status:           RefundStatusSuccess, // Mock 渠道直接成功
		RefundChannel:    sql.NullString{String: mockRefundChannel(payOrder.PayChannelCode), Valid: true},
	}
	if _, err := l.svcCtx.RefundOrderModel.Insert(l.ctx, newRefundOrder); err != nil {
		return nil, err
	}

	// 4.返回退款成功结果
	return &pay.ApplyRefundResp{
		Status:           RefundResultSuccess,
		Msg:              "ok",
		BizOrderId:       bizOrderNo,
		BizRefundOrderId: bizRefundOrderNo,
		RefundOrderNo:    refundOrderNo,
		RefundChannel:    newRefundOrder.RefundChannel.String,
	}, nil
}

// byteOf bool 转 byte（对齐 is_split bit 字段）。
func byteOf(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// mockRefundChannel 根据支付渠道返回 Mock 退款渠道（原路退回）。
func mockRefundChannel(payChannelCode string) string {
	if payChannelCode == "aliPay" {
		return "ALIPAYACCOUNT"
	}
	return "ORIGINAL"
}
