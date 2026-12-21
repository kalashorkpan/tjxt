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
		// CountEnrollByCourseIds 按课程 id 统计报名人数（status in 2,5），返回 course_id -> 数量
		CountEnrollByCourseIds(ctx context.Context, courseIds []int64) (map[int64]int64, error)
		// CountEnrollByUserIds 按用户 id 统计报名课程数（status in 2,5），返回 user_id -> 数量
		CountEnrollByUserIds(ctx context.Context, userIds []int64) (map[int64]int64, error)
		// FindByCourseId 按课程 id 查询一条已支付/已报名的明细
		FindByCourseId(ctx context.Context, courseId int64) (*OrderDetail, error)
		// ListByOrderIdPage 按订单 id 分页查询明细（可选按状态过滤）
		ListByOrderIdPage(ctx context.Context, orderId, status int64, offset, limit int64) ([]*OrderDetail, error)
		// CountByOrderId 按订单 id 统计明细数（可选按状态过滤）
		CountByOrderId(ctx context.Context, orderId, status int64) (int64, error)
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

// ListByOrderIdPage 按订单 id 分页查询明细（status<=0 表示不过滤），按 id 升序。
func (m *customOrderDetailModel) ListByOrderIdPage(ctx context.Context, orderId, status, offset, limit int64) ([]*OrderDetail, error) {
	var query string
	var args []interface{}
	if status > 0 {
		query = fmt.Sprintf("select %s from %s where `order_id` = ? and `status` = ? order by `id` asc limit ?, ?", orderDetailRows, m.table)
		args = []interface{}{orderId, status, offset, limit}
	} else {
		query = fmt.Sprintf("select %s from %s where `order_id` = ? order by `id` asc limit ?, ?", orderDetailRows, m.table)
		args = []interface{}{orderId, offset, limit}
	}
	var resp []*OrderDetail
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByOrderId 按订单 id 统计明细数（status<=0 表示不过滤）。
func (m *customOrderDetailModel) CountByOrderId(ctx context.Context, orderId, status int64) (int64, error) {
	var query string
	var args []interface{}
	if status > 0 {
		query = fmt.Sprintf("select count(*) from %s where `order_id` = ? and `status` = ?", m.table)
		args = []interface{}{orderId, status}
	} else {
		query = fmt.Sprintf("select count(*) from %s where `order_id` = ?", m.table)
		args = []interface{}{orderId}
	}
	var count int64
	err := m.QueryRowNoCacheCtx(ctx, &count, query, args...)
	if err != nil {
		return 0, err
	}
	return count, nil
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

// enrollCountRow 报名统计行（group by 结果）。
type enrollCountRow struct {
	Id  int64 `db:"id"`
	Cnt int64 `db:"cnt"`
}

// CountEnrollByCourseIds 按课程 id 统计报名人数（已支付 status=2 或 已报名 status=5）。
func (m *customOrderDetailModel) CountEnrollByCourseIds(ctx context.Context, courseIds []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(courseIds))
	if len(courseIds) == 0 {
		return result, nil
	}
	query := fmt.Sprintf("select `course_id` as `id`, count(*) as `cnt` from %s where `course_id` in (%s) and `status` in (2, 5) group by `course_id`", m.table, placeholders(len(courseIds)))
	args := make([]interface{}, len(courseIds))
	for i, id := range courseIds {
		args[i] = id
	}
	var rows []*enrollCountRow
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.Id] = r.Cnt
	}
	return result, nil
}

// CountEnrollByUserIds 按用户 id 统计报名课程数（已支付 status=2 或 已报名 status=5）。
func (m *customOrderDetailModel) CountEnrollByUserIds(ctx context.Context, userIds []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(userIds))
	if len(userIds) == 0 {
		return result, nil
	}
	query := fmt.Sprintf("select `user_id` as `id`, count(*) as `cnt` from %s where `user_id` in (%s) and `status` in (2, 5) group by `user_id`", m.table, placeholders(len(userIds)))
	args := make([]interface{}, len(userIds))
	for i, id := range userIds {
		args[i] = id
	}
	var rows []*enrollCountRow
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.Id] = r.Cnt
	}
	return result, nil
}

// FindByCourseId 按课程 id 查询一条已支付/已报名的明细（用于判断购买/报名状态）。
func (m *customOrderDetailModel) FindByCourseId(ctx context.Context, courseId int64) (*OrderDetail, error) {
	query := fmt.Sprintf("select %s from %s where `course_id` = ? and `status` in (2, 5) order by `id` desc limit 1", orderDetailRows, m.table)
	var resp OrderDetail
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, courseId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}
