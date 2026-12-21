package payservicelogic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/pay/model"
	"tianji/app/pay/rpc/internal/svc"
	"tianji/app/pay/rpc/pay"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyPayOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyPayOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyPayOrderLogic {
	return &ApplyPayOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ApplyPayOrder 申请支付单（Mock 渠道），返回支付二维码 url。
func (l *ApplyPayOrderLogic) ApplyPayOrder(in *pay.ApplyPayOrderReq) (*pay.ApplyPayOrderResp, error) {
	// 1.幂等校验：查是否已有支付单
	oldOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, in.GetBizOrderNo())
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}

	payOrderNo := snowflake.Next()
	var qrCodeUrl string

	if oldOrder != nil {
		// 已存在支付单
		if oldOrder.Status == 3 {
			// 已支付，返回错误
			return nil, errcodeNew("支付单已支付")
		}
		if oldOrder.Status == 2 {
			return nil, errcodeNew("支付单已关闭")
		}
		// 已有二维码直接返回
		if oldOrder.QrCodeUrl.Valid && oldOrder.QrCodeUrl.String != "" {
			return &pay.ApplyPayOrderResp{PayUrl: oldOrder.QrCodeUrl.String}, nil
		}
		// 复用旧支付单号
		payOrderNo = oldOrder.PayOrderNo
	}

	// 2.Mock 渠道生成支付二维码（无真实第三方 SDK）
	qrCodeUrl = mockQrCodeUrl(payOrderNo, in.GetAmount())

	if oldOrder == nil {
		// 首次创建支付单
		newOrder := &model.PayOrder{
			Id:             snowflake.Next(),
			BizOrderNo:     in.GetBizOrderNo(),
			PayOrderNo:     payOrderNo,
			BizUserId:      in.GetBizUserId(),
			PayChannelCode: in.GetPayChannelCode(),
			Amount:         in.GetAmount(),
			PayType:        in.GetPayType(),
			ExpandJson:     in.GetOrderInfo(),
			Status:         PayStatusWaitBuyerPay,
			PayOverTime:    time.Now().Add(120 * time.Minute),
			QrCodeUrl:      sql.NullString{String: qrCodeUrl, Valid: true},
		}
		if _, err := l.svcCtx.PayOrderModel.Insert(l.ctx, newOrder); err != nil {
			return nil, err
		}
	} else {
		// 更新二维码
		if err := l.svcCtx.PayOrderModel.UpdateQrCode(l.ctx, oldOrder.Id, qrCodeUrl); err != nil {
			return nil, err
		}
	}

	return &pay.ApplyPayOrderResp{PayUrl: qrCodeUrl}, nil
}
