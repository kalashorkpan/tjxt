package payservicelogic

import (
	"context"

	"tianji/app/pay/model"
	"tianji/app/pay/rpc/internal/svc"
	"tianji/app/pay/rpc/pay"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPayResultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryPayResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPayResultLogic {
	return &QueryPayResultLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryPayResult 查询支付结果。
func (l *QueryPayResultLogic) QueryPayResult(in *pay.QueryPayResultReq) (*pay.QueryPayResultResp, error) {
	payOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, in.GetBizOrderNo())
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcodeNew("支付单不存在")
		}
		return nil, err
	}

	resp := &pay.QueryPayResultResp{
		BizOrderId: payOrder.BizOrderNo,
		PayOrderNo: payOrder.PayOrderNo,
		PayChannel: payOrder.PayChannelCode,
	}

	switch payOrder.Status {
	case PayStatusTradeSuccess:
		resp.Status = 3 // 成功
		if payOrder.PaySuccessTime.Valid {
			resp.SuccessTime = payOrder.PaySuccessTime.Time.Unix()
		}
	case PayStatusNotCommit, PayStatusWaitBuyerPay:
		resp.Status = 1 // 支付中
	default:
		resp.Status = 2 // 失败
		resp.Msg = payOrder.ResultMsg
	}
	return resp, nil
}
