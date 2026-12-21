package payservicelogic

import (
	"context"

	"tianji/app/pay/model"
	"tianji/app/pay/rpc/internal/svc"
	"tianji/app/pay/rpc/pay"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundResultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryRefundResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundResultLogic {
	return &QueryRefundResultLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryRefundResult 查询退款结果，对齐 Java RefundOrderServiceImpl.queryRefundResult。
func (l *QueryRefundResultLogic) QueryRefundResult(in *pay.QueryRefundResultReq) (*pay.QueryRefundResultResp, error) {
	bizRefundOrderNo := in.GetBizRefundOrderNo()

	refundOrder, err := l.svcCtx.RefundOrderModel.FindByBizRefundOrderNo(l.ctx, bizRefundOrderNo)
	if err != nil {
		if err == model.ErrNotFound {
			// 退款单不存在
			return nil, errcodeNew("退款单不存在")
		}
		return nil, err
	}

	resp := &pay.QueryRefundResultResp{
		BizOrderId:       refundOrder.BizOrderNo,
		BizRefundOrderId: refundOrder.BizRefundOrderNo,
		RefundOrderNo:    refundOrder.RefundOrderNo,
	}
	if refundOrder.RefundChannel.Valid {
		resp.RefundChannel = refundOrder.RefundChannel.String
	}

	switch refundOrder.Status {
	case RefundStatusSuccess:
		resp.Status = RefundResultSuccess
		resp.Msg = "ok"
	case RefundStatusFailed:
		resp.Status = RefundResultFailed
		resp.Msg = refundOrder.ResultMsg
	default:
		resp.Status = RefundResultRunning
		resp.Msg = refundOrder.ResultMsg
	}

	return resp, nil
}
