package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/pay/api/internal/types"
	"tianji/app/pay/model"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApplyPayOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyPayOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyPayOrderLogic {
	return &ApplyPayOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ApplyPayOrder 申请支付单（HTTP 入口，管理端/直连），返回支付二维码 url。
// 前端用户实际走 trade 服务经 zRPC 调 pay rpc；本接口作为 HTTP 直连入口保留。
func (l *ApplyPayOrderLogic) ApplyPayOrder(req *types.PayApplyDTO) (resp string, err error) {
	// 1.幂等校验
	oldOrder, err := l.svcCtx.PayOrderModel.FindOneByBizOrderNo(l.ctx, req.BizOrderNo)
	if err != nil && err != model.ErrNotFound {
		return "", err
	}

	payOrderNo := snowflake.Next()
	var qrCodeUrl string

	if oldOrder != nil {
		if oldOrder.Status == PayStatusTradeSuccess {
			return "", errcodeNew("支付单已支付")
		}
		if oldOrder.Status == PayStatusTradeClosed {
			return "", errcodeNew("支付单已关闭")
		}
		if oldOrder.QrCodeUrl.Valid && oldOrder.QrCodeUrl.String != "" {
			return oldOrder.QrCodeUrl.String, nil
		}
		payOrderNo = oldOrder.PayOrderNo
	}

	// 2.Mock 渠道生成二维码
	qrCodeUrl = "mock://pay/qrcode?payOrderNo=" + int64ToStr(payOrderNo) + "&amount=" + int64ToStr(req.Amount)

	if oldOrder == nil {
		newOrder := &model.PayOrder{
			Id:             snowflake.Next(),
			BizOrderNo:     req.BizOrderNo,
			PayOrderNo:     payOrderNo,
			BizUserId:      req.BizUserId,
			PayChannelCode: req.PayChannelCode,
			Amount:         req.Amount,
			PayType:        req.PayType,
			ExpandJson:     req.OrderInfo,
			Status:         PayStatusWaitBuyerPay,
			PayOverTime:    time.Now().Add(120 * time.Minute),
			QrCodeUrl:      sql.NullString{String: qrCodeUrl, Valid: true},
		}
		if _, err := l.svcCtx.PayOrderModel.Insert(l.ctx, newOrder); err != nil {
			return "", err
		}
	} else {
		if err := l.svcCtx.PayOrderModel.UpdateQrCode(l.ctx, oldOrder.Id, qrCodeUrl); err != nil {
			return "", err
		}
	}
	return qrCodeUrl, nil
}
