// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundDetailByDetailIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundDetailByDetailIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundDetailByDetailIdLogic {
	return &QueryRefundDetailByDetailIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryRefundDetailByDetailId 根据子订单 id 查询退款详情，对齐 Java RefundApplyServiceImpl.queryRefundDetailByDetailId。
func (l *QueryRefundDetailByDetailIdLogic) QueryRefundDetailByDetailId(idStr string) (resp *types.RefundApplyVO, err error) {
	detailId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}

	// 查询申请记录，取最近一次
	refundApplies, err := l.svcCtx.RefundApplyModel.ListByDetailId(l.ctx, detailId)
	if err != nil {
		return nil, err
	}
	if len(refundApplies) == 0 {
		return nil, nil
	}
	apply := refundApplies[0]

	return &types.RefundApplyVO{
		Id:            apply.Id,
		OrderDetailId: apply.OrderDetailId,
		Status:        int(apply.Status),
		Reason:        apply.RefundReason,
	}, nil
}
