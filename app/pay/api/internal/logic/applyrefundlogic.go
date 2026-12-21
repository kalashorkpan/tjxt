// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"
	"tianji/app/pay/model"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyRefundLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyRefundLogic {
	return &ApplyRefundLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ApplyRefund 申请退款（Mock 渠道：直接退款成功）。
// HTTP 直连入口，业务主流程经 trade 服务走 pay rpc；此处保留独立入口。
func (l *ApplyRefundLogic) ApplyRefund(req *types.RefundApplyDTO) (resp *types.RefundResultDTO, err error) {
	bizRefundOrderNo := req.BizRefundOrderId
	refundAmount := int64(req.Amount)

	// 1.幂等校验：查是否已有退款单
	oldRefundOrder, err := l.svcCtx.RefundOrderModel.FindByBizRefundOrderNo(l.ctx, bizRefundOrderNo)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}
	if oldRefundOrder != nil {
		if oldRefundOrder.Status == RefundStatusSuccess {
			return nil, errcodeNew("重复退款")
		}
		if oldRefundOrder.Status == RefundStatusFailed {
			return nil, errcodeNew("退款失败")
		}
		return &types.RefundResultDTO{
			Status:   int(oldRefundOrder.Status),
			RefundNo: int64ToStr(oldRefundOrder.RefundOrderNo),
		}, nil
	}

	// 2.查询支付单（bizRefundOrderId 同时用作业务订单号定位）
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, bizRefundOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcodeNew("支付单不存在")
		}
		return nil, err
	}
	if payOrder.Status != PayStatusTradeSuccess {
		return nil, errcodeNew("订单尚未支付，无法退款")
	}

	// 3.创建退款单（Mock 渠道直接退款成功）
	refundOrderNo := snowflake.Next()
	newRefundOrder := &model.RefundOrder{
		Id:               snowflake.Next(),
		BizOrderNo:       payOrder.BizOrderNo,
		BizRefundOrderNo: bizRefundOrderNo,
		PayOrderNo:       payOrder.PayOrderNo,
		RefundOrderNo:    refundOrderNo,
		RefundAmount:     refundAmount,
		TotalAmount:      payOrder.Amount,
		IsSplit:          byteOf(refundAmount != payOrder.Amount),
		PayChannelCode:   payOrder.PayChannelCode,
		Status:           RefundStatusSuccess,
		RefundChannel:    sql.NullString{String: mockRefundChannel(payOrder.PayChannelCode), Valid: true},
	}
	if _, err := l.svcCtx.RefundOrderModel.Insert(l.ctx, newRefundOrder); err != nil {
		return nil, err
	}

	return &types.RefundResultDTO{
		Status:   int(newRefundOrder.Status),
		RefundNo: int64ToStr(refundOrderNo),
	}, nil
}
