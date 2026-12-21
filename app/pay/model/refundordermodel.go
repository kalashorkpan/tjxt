package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RefundOrderModel = (*customRefundOrderModel)(nil)

type (
	// RefundOrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRefundOrderModel.
	RefundOrderModel interface {
		refundOrderModel
		// FindByBizRefundOrderNo 按业务退款单号查询
		FindByBizRefundOrderNo(ctx context.Context, bizRefundOrderNo int64) (*RefundOrder, error)
		// UpdateRefundResult 更新退款结果（状态/渠道/结果码/结果信息）
		UpdateRefundResult(ctx context.Context, id, status int64, refundChannel, resultCode, resultMsg string) error
		// ListRunningByPage 分页查询退款中的单据（定时任务对账用）
		ListRunningByPage(ctx context.Context, offset, limit int64) ([]*RefundOrder, error)
	}

	customRefundOrderModel struct {
		*defaultRefundOrderModel
	}
)

// NewRefundOrderModel returns a model for the database table.
func NewRefundOrderModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) RefundOrderModel {
	return &customRefundOrderModel{
		defaultRefundOrderModel: newRefundOrderModel(conn, c, opts...),
	}
}

// FindByBizRefundOrderNo 按业务退款单号查询。
func (m *customRefundOrderModel) FindByBizRefundOrderNo(ctx context.Context, bizRefundOrderNo int64) (*RefundOrder, error) {
	query := fmt.Sprintf("select %s from %s where `biz_refund_order_no` = ? limit 1", refundOrderRows, m.table)
	var resp RefundOrder
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, bizRefundOrderNo)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateRefundResult 更新退款结果。
func (m *customRefundOrderModel) UpdateRefundResult(ctx context.Context, id, status int64, refundChannel, resultCode, resultMsg string) error {
	query := fmt.Sprintf("update %s set `status` = ?, `refund_channel` = ?, `result_code` = ?, `result_msg` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, status, refundChannel, resultCode, resultMsg, id)
	return err
}

// ListRunningByPage 分页查询退款中的单据。
func (m *customRefundOrderModel) ListRunningByPage(ctx context.Context, offset, limit int64) ([]*RefundOrder, error) {
	query := fmt.Sprintf("select %s from %s where `status` = 1 order by `id` asc limit ? offset ?", refundOrderRows, m.table)
	var resp []*RefundOrder
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, limit, offset)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
