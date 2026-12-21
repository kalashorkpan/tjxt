// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type NextRefundApplyToApproveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewNextRefundApplyToApproveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NextRefundApplyToApproveLogic {
	return &NextRefundApplyToApproveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// NextRefundApplyToApprove 查询下一个待审批的退款申请，对齐 Java RefundApplyServiceImpl.nextRefundApplyToApprove。
func (l *NextRefundApplyToApproveLogic) NextRefundApplyToApprove() (resp *types.RefundApplyVO, err error) {
	apply, err := l.svcCtx.RefundApplyModel.NextToApprove(l.ctx)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, nil // 无待审批记录
		}
		return nil, err
	}

	return &types.RefundApplyVO{
		Id:            apply.Id,
		OrderDetailId: apply.OrderDetailId,
		Status:        int(apply.Status),
		Reason:        apply.RefundReason,
	}, nil
}
