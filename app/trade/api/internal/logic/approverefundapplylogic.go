// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveRefundApplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveRefundApplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveRefundApplyLogic {
	return &ApproveRefundApplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ApproveRefundApply 审批退款申请，对齐 Java RefundApplyServiceImpl.approveRefundApply。
// 同意退款后仅更新状态，实际退款由定时任务轮询「同意退款」申请后调用 pay 完成。
func (l *ApproveRefundApplyLogic) ApproveRefundApply(req *types.ApproveFormDTO) error {
	// 1.查询申请
	apply, err := l.svcCtx.RefundApplyModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("退款申请不存在")
		}
		return err
	}
	// 2.判断状态是否待审批
	if apply.Status != RefundStatusUnApprove {
		return errcode.New("已审批订单，无法再次审批")
	}

	// 3.更新审批结果
	status := int64(RefundStatusReject)
	if req.Agree {
		status = RefundStatusAgree
	}
	approver := authctx.UserID(l.ctx)
	if err := l.svcCtx.RefundApplyModel.UpdateApproval(l.ctx, apply.Id, status, approver, "", ""); err != nil {
		return errcode.ErrDbUpdate
	}

	// 4.更新子订单退款状态
	if err := l.svcCtx.OrderDetailModel.UpdateRefundStatusById(l.ctx, apply.OrderDetailId, status); err != nil {
		return err
	}

	return nil
}
