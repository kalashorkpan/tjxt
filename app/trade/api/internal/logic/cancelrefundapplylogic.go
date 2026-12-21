// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type CancelRefundApplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCancelRefundApplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelRefundApplyLogic {
	return &CancelRefundApplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CancelRefundApply 取消退款申请，对齐 Java RefundApplyServiceImpl.cancelRefundApply。
func (l *CancelRefundApplyLogic) CancelRefundApply(req *types.RefundCancelDTO) error {
	// 1.查询退款申请
	apply, err := l.svcCtx.RefundApplyModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil // 记录不存在，幂等返回
		}
		return err
	}
	// 2.判断状态是否待审批
	if apply.Status != RefundStatusUnApprove {
		return errcode.New("申请已完成审批或退款，不能撤销")
	}

	// 3.更新退款记录状态为取消
	if _, err := l.svcCtx.RefundApplyModel.UpdateStatus(l.ctx, apply.Id, RefundStatusCancel, RefundStatusUnApprove, "学员取消退款"); err != nil {
		return errcode.ErrDbUpdate
	}

	// 4.更新子订单退款状态
	if err := l.svcCtx.OrderDetailModel.UpdateRefundStatusById(l.ctx, apply.OrderDetailId, RefundStatusCancel); err != nil {
		return err
	}

	return nil
}
