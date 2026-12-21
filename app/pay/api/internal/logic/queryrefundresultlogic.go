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

type QueryRefundResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundResultLogic {
	return &QueryRefundResultLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryRefundResult 查询退款结果。
func (l *QueryRefundResultLogic) QueryRefundResult(bizRefundOrderIdStr string) (resp *types.RefundResultDTO, err error) {
	bizRefundOrderId, err := parseInt64(bizRefundOrderIdStr)
	if err != nil {
		return nil, errcodeNew("参数不合法")
	}
	refundOrder, err := l.svcCtx.RefundOrderModel.FindByBizRefundOrderNo(l.ctx, bizRefundOrderId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcodeNew("退款单不存在")
		}
		return nil, err
	}
	return &types.RefundResultDTO{
		Status:   int(refundOrder.Status),
		RefundNo: int64ToStr(refundOrder.RefundOrderNo),
	}, nil
}
