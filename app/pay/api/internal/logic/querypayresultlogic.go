// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"
	"tianji/app/pay/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPayResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPayResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPayResultLogic {
	return &QueryPayResultLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryPayResult 查询支付结果。
func (l *QueryPayResultLogic) QueryPayResult(bizOrderIdStr string) (resp *types.PayResultDTO, err error) {
	bizOrderId, err := parseInt64(bizOrderIdStr)
	if err != nil {
		return nil, errcodeNew("参数不合法")
	}
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, bizOrderId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcodeNew("支付单不存在")
		}
		return nil, err
	}

	resp = &types.PayResultDTO{
		BizOrderId: payOrder.BizOrderNo,
		PayOrderNo: payOrder.PayOrderNo,
		PayChannel: payOrder.PayChannelCode,
	}
	switch payOrder.Status {
	case PayStatusTradeSuccess:
		resp.Status = PayResultSuccess
		if payOrder.PaySuccessTime.Valid {
			resp.SuccessTime = payOrder.PaySuccessTime.Time.Unix()
		}
	case PayStatusNotCommit, PayStatusWaitBuyerPay:
		resp.Status = PayResultPaying
	default:
		resp.Status = PayResultFailed
		resp.Msg = payOrder.ResultMsg
	}
	return resp, nil
}
