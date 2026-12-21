package model

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrderModel = (*customOrderModel)(nil)

type (
	// OrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderModel.
	OrderModel interface {
		orderModel
		// FindByUserIdPage 分页查询用户订单（可选按状态过滤），按创建时间倒序
		FindByUserIdPage(ctx context.Context, userId int64, status int64, offset, limit int64) ([]*Order, error)
		// CountByUserId 统计用户订单数
		CountByUserId(ctx context.Context, userId int64, status int64) (int64, error)
		// UpdateStatus 更新订单状态（乐观锁：仅当当前状态为 oldStatus 时更新）
		UpdateStatus(ctx context.Context, id, newStatus, oldStatus int64, message string) (bool, error)
		// MarkPaySuccess 支付成功：更新状态为已支付 + 支付渠道 + 支付单号 + 支付时间
		MarkPaySuccess(ctx context.Context, id int64, payChannel string, payOrderNo int64, payTime interface{}) error
		// ListExpiredNoPayOrders 查询超时未支付订单（定时任务用）
		ListExpiredNoPayOrders(ctx context.Context, expireBefore string, limit int64) ([]*Order, error)
	}

	customOrderModel struct {
		*defaultOrderModel
	}
)

// NewOrderModel returns a model for the database table.
func NewOrderModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) OrderModel {
	return &customOrderModel{
		defaultOrderModel: newOrderModel(conn, c, opts...),
	}
}

// FindByUserIdPage 分页查询用户订单。
func (m *customOrderModel) FindByUserIdPage(ctx context.Context, userId, status, offset, limit int64) ([]*Order, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `deleted` = 0", orderRows, m.table)
	var args []interface{}
	args = append(args, userId)
	if status != 0 {
		query += " and `status` = ?"
		args = append(args, status)
	}
	query += " order by `create_time` desc limit ?, ?"
	args = append(args, offset, limit)

	var resp []*Order
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByUserId 统计用户订单数。
func (m *customOrderModel) CountByUserId(ctx context.Context, userId, status int64) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `user_id` = ? and `deleted` = 0", m.table)
	var args []interface{}
	args = append(args, userId)
	if status != 0 {
		query += " and `status` = ?"
		args = append(args, status)
	}
	var count int64
	err := m.QueryRowNoCacheCtx(ctx, &count, query, args...)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// UpdateStatus 更新订单状态（乐观锁，仅当当前状态为 oldStatus 时更新）。
func (m *customOrderModel) UpdateStatus(ctx context.Context, id, newStatus, oldStatus int64, message string) (bool, error) {
	orderIdKey := fmt.Sprintf("%s%v", cacheOrderIdPrefix, id)
	query := fmt.Sprintf("update %s set `status` = ?, `message` = ? where `id` = ? and `status` = ? and `deleted` = 0", m.table)
	res, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, newStatus, message, id, oldStatus)
	}, orderIdKey)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// MarkPaySuccess 支付成功更新订单状态（乐观锁：仅当状态为待支付=1 时更新）。
func (m *customOrderModel) MarkPaySuccess(ctx context.Context, id int64, payChannel string, payOrderNo int64, payTime interface{}) error {
	orderIdKey := fmt.Sprintf("%s%v", cacheOrderIdPrefix, id)
	query := fmt.Sprintf("update %s set `status` = 2, `pay_channel` = ?, `pay_order_no` = ?, `pay_time` = ?, `message` = '用户支付成功' where `id` = ? and `status` = 1", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, payChannel, payOrderNo, payTime, id)
	}, orderIdKey)
	return err
}

// ListExpiredNoPayOrders 查询创建时间早于 expireBefore 的待支付订单（定时任务用）。
func (m *customOrderModel) ListExpiredNoPayOrders(ctx context.Context, expireBefore string, limit int64) ([]*Order, error) {
	query := fmt.Sprintf("select %s from %s where `status` = 1 and `create_time` < ? and `deleted` = 0 order by `create_time` asc limit ?", orderRows, m.table)
	var list []*Order
	err := m.QueryRowsNoCacheCtx(ctx, &list, query, expireBefore, limit)
	return list, err
}
