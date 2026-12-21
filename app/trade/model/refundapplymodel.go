package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RefundApplyModel = (*customRefundApplyModel)(nil)

type (
	// RefundApplyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRefundApplyModel.
	RefundApplyModel interface {
		refundApplyModel
		// ListByDetailId 按订单明细 id 查询退款记录，按 id 倒序（最新在前）
		ListByDetailId(ctx context.Context, orderDetailId int64) ([]*RefundApply, error)
		// FindByPage 分页查询退款申请（可选按状态过滤）
		FindByPage(ctx context.Context, status int64, offset, limit int64) ([]*RefundApply, int64, error)
		// NextToApprove 查询下一个待审批的退款申请（status=1，按 create_time 升序）
		NextToApprove(ctx context.Context) (*RefundApply, error)
		// ListByStatus 查询指定状态的退款申请（定时任务用，分页）
		ListByStatus(ctx context.Context, status int64, offset, limit int64) ([]*RefundApply, error)
		// UpdateApproval 审批：更新状态/审批人/审批意见/备注/审批时间
		UpdateApproval(ctx context.Context, id, status, approver int64, opinion, remark string) error
		// UpdateStatus 更新退款状态 + 状态描述（乐观锁：仅当当前状态为 oldStatus 时更新）
		UpdateStatus(ctx context.Context, id, newStatus, oldStatus int64, message string) (bool, error)
		// UpdateRefundResult 更新退款结果（状态/退款单号/渠道/失败原因/完成时间）
		UpdateRefundResult(ctx context.Context, id, status int64, refundOrderNo int64, refundChannel, failedReason, message string) error
	}

	customRefundApplyModel struct {
		*defaultRefundApplyModel
	}
)

// NewRefundApplyModel returns a model for the database table.
func NewRefundApplyModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) RefundApplyModel {
	return &customRefundApplyModel{
		defaultRefundApplyModel: newRefundApplyModel(conn, c, opts...),
	}
}

// ListByDetailId 按订单明细 id 查询退款记录。
func (m *customRefundApplyModel) ListByDetailId(ctx context.Context, orderDetailId int64) ([]*RefundApply, error) {
	query := fmt.Sprintf("select %s from %s where `order_detail_id` = ? order by `id` desc", refundApplyRows, m.table)
	var resp []*RefundApply
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, orderDetailId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByPage 分页查询退款申请。
func (m *customRefundApplyModel) FindByPage(ctx context.Context, status int64, offset, limit int64) ([]*RefundApply, int64, error) {
	countQuery := fmt.Sprintf("select count(*) from %s where 1=1", m.table)
	query := fmt.Sprintf("select %s from %s where 1=1", refundApplyRows, m.table)
	var args []interface{}
	if status != 0 {
		countQuery += " and `status` = ?"
		query += " and `status` = ?"
		args = append(args, status)
	}

	var total int64
	if err := m.QueryRowsNoCacheCtx(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*RefundApply{}, 0, nil
	}

	query += " order by `id` desc limit ? offset ?"
	args = append(args, limit, offset)
	var resp []*RefundApply
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, 0, err
	}
	return resp, total, nil
}

// NextToApprove 查询下一个待审批的退款申请。
func (m *customRefundApplyModel) NextToApprove(ctx context.Context) (*RefundApply, error) {
	query := fmt.Sprintf("select %s from %s where `status` = 1 order by `create_time` asc limit 1", refundApplyRows, m.table)
	var resp RefundApply
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListByStatus 查询指定状态的退款申请（分页）。
func (m *customRefundApplyModel) ListByStatus(ctx context.Context, status int64, offset, limit int64) ([]*RefundApply, error) {
	query := fmt.Sprintf("select %s from %s where `status` = ? order by `id` asc limit ? offset ?", refundApplyRows, m.table)
	var resp []*RefundApply
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, status, limit, offset)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateApproval 审批更新。
func (m *customRefundApplyModel) UpdateApproval(ctx context.Context, id, status, approver int64, opinion, remark string) error {
	query := fmt.Sprintf("update %s set `status` = ?, `approver` = ?, `approve_opinion` = ?, `remark` = ?, `approve_time` = now(), `message` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, status, approver, opinion, remark, refundStatusMessage(status), id)
	return err
}

// UpdateStatus 更新退款状态（乐观锁）。
func (m *customRefundApplyModel) UpdateStatus(ctx context.Context, id, newStatus, oldStatus int64, message string) (bool, error) {
	query := fmt.Sprintf("update %s set `status` = ?, `message` = ? where `id` = ? and `status` = ?", m.table)
	res, err := m.ExecNoCacheCtx(ctx, query, newStatus, message, id, oldStatus)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// UpdateRefundResult 更新退款结果。
func (m *customRefundApplyModel) UpdateRefundResult(ctx context.Context, id, status int64, refundOrderNo int64, refundChannel, failedReason, message string) error {
	query := fmt.Sprintf("update %s set `status` = ?, `refund_order_no` = ?, `refund_channel` = ?, `failed_reason` = ?, `finish_time` = now(), `message` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, status, refundOrderNo, refundChannel, failedReason, message, id)
	return err
}

// refundStatusMessage 退款状态描述。
func refundStatusMessage(status int64) string {
	switch status {
	case 1:
		return "待审批"
	case 2:
		return "学员取消退款"
	case 3:
		return "同意退款"
	case 4:
		return "拒绝退款"
	case 5:
		return "退款成功"
	case 6:
		return "退款失败"
	default:
		return ""
	}
}
