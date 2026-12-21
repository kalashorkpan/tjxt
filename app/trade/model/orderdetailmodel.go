package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrderDetailModel = (*customOrderDetailModel)(nil)

type (
	// OrderDetailModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderDetailModel.
	OrderDetailModel interface {
		orderDetailModel
		// ListByOrderId 按订单 id 查询明细
		ListByOrderId(ctx context.Context, orderId int64) ([]*OrderDetail, error)
		// ListByOrderIds 批量按订单 id 查询明细
		ListByOrderIds(ctx context.Context, orderIds []int64) ([]*OrderDetail, error)
		// UpdateStatusByOrderId 按订单 id 更新明细状态
		UpdateStatusByOrderId(ctx context.Context, orderId, status int64) error
		// MarkSuccessByOrderId 支付成功：按订单 id 更新明细为已支付
		MarkSuccessByOrderId(ctx context.Context, orderId int64, payChannel string) error
		// ListCourseIdsByOrderId 查询订单包含的课程 id 列表
		ListCourseIdsByOrderId(ctx context.Context, orderId int64) ([]int64, error)
		// InsertBatch 批量插入明细
		InsertBatch(ctx context.Context, details []*OrderDetail) error
		// UpdateRefundStatusById 按明细 id 更新退款状态
		UpdateRefundStatusById(ctx context.Context, id, refundStatus int64) error
	}

	customOrderDetailModel struct {
		*defaultOrderDetailModel
	}
)

// NewOrderDetailModel returns a model for the database table.
func NewOrderDetailModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) OrderDetailModel {
	return &customOrderDetailModel{
		defaultOrderDetailModel: newOrderDetailModel(conn, c, opts...),
	}
}

// ListByOrderId 按订单 id 查询明细。
func (m *customOrderDetailModel) ListByOrderId(ctx context.Context, orderId int64) ([]*OrderDetail, error) {
	query := fmt.Sprintf("select %s from %s where `order_id` = ?", orderDetailRows, m.table)
	var resp []*OrderDetail
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, orderId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ListByOrderIds 批量按订单 id 查询明细。
func (m *customOrderDetailModel) ListByOrderIds(ctx context.Context, orderIds []int64) ([]*OrderDetail, error) {
	if len(orderIds) == 0 {
		return nil, nil
	}
	query := fmt.Sprintf("select %s from %s where `order_id` in (%s)", orderDetailRows, m.table, placeholders(len(orderIds)))
	args := make([]interface{}, len(orderIds))
	for i, id := range orderIds {
		args[i] = id
	}
	var resp []*OrderDetail
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateStatusByOrderId 按订单 id 更新明细状态。
func (m *customOrderDetailModel) UpdateStatusByOrderId(ctx context.Context, orderId, status int64) error {
	query := fmt.Sprintf("update %s set `status` = ? where `order_id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, status, orderId)
	return err
}

// MarkSuccessByOrderId 支付成功：按订单 id 更新明细为已支付。
func (m *customOrderDetailModel) MarkSuccessByOrderId(ctx context.Context, orderId int64, payChannel string) error {
	query := fmt.Sprintf("update %s set `status` = 2, `pay_channel` = ? where `order_id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, payChannel, orderId)
	return err
}

// ListCourseIdsByOrderId 查询订单包含的课程 id 列表。
func (m *customOrderDetailModel) ListCourseIdsByOrderId(ctx context.Context, orderId int64) ([]int64, error) {
	query := fmt.Sprintf("select `course_id` from %s where `order_id` = ?", m.table)
	var ids []int64
	err := m.QueryRowsNoCacheCtx(ctx, &ids, query, orderId)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// InsertBatch 批量插入明细（事务）。
func (m *customOrderDetailModel) InsertBatch(ctx context.Context, details []*OrderDetail) error {
	if len(details) == 0 {
		return nil
	}
	return m.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		for _, d := range details {
			query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, orderDetailRowsExpectAutoSet)
			if _, err := session.ExecCtx(ctx, query, d.Id, d.OrderId, d.UserId, d.CourseId, d.Price, d.Name, d.CoverUrl, d.ValidDuration, d.CourseExpireTime, d.DiscountAmount, d.RealPayAmount, d.Status, d.RefundStatus, d.PayChannel, d.Creater, d.Updater); err != nil {
				return err
			}
		}
		return nil
	})
}

// placeholders 生成 n 个逗号分隔的 "?" 占位符。
func placeholders(n int) string {
	b := make([]byte, 0, n*2-1)
	for i := 0; i < n; i++ {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '?')
	}
	return string(b)
}

// UpdateRefundStatusById 按明细 id 更新退款状态。
func (m *customOrderDetailModel) UpdateRefundStatusById(ctx context.Context, id, refundStatus int64) error {
	query := fmt.Sprintf("update %s set `refund_status` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, refundStatus, id)
	return err
}
