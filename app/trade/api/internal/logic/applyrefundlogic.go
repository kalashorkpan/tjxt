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

type ApplyRefundLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyRefundLogic {
	return &ApplyRefundLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleIDStudent 学员角色 id（对齐 role 表 student=2）
const RoleIDStudent = 2

// ApplyRefund 申请退款，对齐 Java RefundApplyServiceImpl.applyRefund。
func (l *ApplyRefundLogic) ApplyRefund(req *types.RefundFormDTO) error {
	userId := authctx.UserID(l.ctx)

	// 1.查询订单明细
	detail, err := l.svcCtx.OrderDetailModel.FindOne(l.ctx, req.OrderDetailId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("订单不存在")
		}
		return err
	}
	if detail.RealPayAmount == 0 {
		return errcode.New("免费课程不能退款")
	}

	// 2.查询订单
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, detail.OrderId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("订单不存在")
		}
		return err
	}
	if order.Status != OrderStatusPayed && order.Status != OrderStatusRefunded {
		return errcode.New("订单状态未支付或已完结，不能退款")
	}

	// 3.判断是否学员（JWT roleId == 2 为学员，对齐 Java UserType.STUDENT=2）
	isStudent := authctx.RoleID(l.ctx) == RoleIDStudent
	if userId != detail.UserId && isStudent {
		// 申请人不是订单用户且是学员，无权限
		return errcode.New("无退款权限")
	}

	// 4.查询已申请的退款次数
	refundApplies, err := l.svcCtx.RefundApplyModel.ListByDetailId(l.ctx, req.OrderDetailId)
	if err != nil {
		return err
	}
	if isStudent && len(refundApplies) >= 2 {
		return errcode.New("退款次数过多")
	}
	// 5.判断最近一次退款是否进行中
	if len(refundApplies) > 0 && refundInProgress(refundApplies[0].Status) {
		return errcode.New("退款申请正在处理中")
	}

	// 6.提交退款申请
	status := int64(RefundStatusUnApprove)
	message := "学员申请退款"
	if !isStudent {
		status = RefundStatusAgree
		message = "管理员直接退款"
	}
	refundApply := &model.RefundApply{
		Id:            snowflakeNext(),
		OrderDetailId: detail.Id,
		OrderId:       detail.OrderId,
		UserId:        detail.UserId,
		RefundAmount:  detail.RealPayAmount,
		Status:        status,
		RefundReason:  req.Reason,
		Message:       message,
		Creater:       userId,
		Updater:       userId,
	}
	if _, err := l.svcCtx.RefundApplyModel.Insert(l.ctx, refundApply); err != nil {
		return errcode.ErrDbSave
	}

	// 7.更新订单状态为已退款
	if _, err := l.svcCtx.OrderModel.UpdateStatus(l.ctx, order.Id, OrderStatusRefunded, order.Status, message); err != nil {
		return errcode.ErrDbUpdate
	}

	// 8.更新订单明细退款状态
	if err := l.svcCtx.OrderDetailModel.UpdateRefundStatusById(l.ctx, detail.Id, status); err != nil {
		return err
	}

	return nil
}

// refundInProgress 退款是否进行中（待审批/同意退款）。
func refundInProgress(status int64) bool {
	return status == RefundStatusUnApprove || status == RefundStatusAgree
}
