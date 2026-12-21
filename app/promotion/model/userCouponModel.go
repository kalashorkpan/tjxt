package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserCouponModel = (*customUserCouponModel)(nil)

type (
	// UserCouponModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserCouponModel.
	UserCouponModel interface {
		userCouponModel
		// FindByIds 批量查询用户券
		FindByIds(ctx context.Context, ids []int64) ([]*UserCoupon, error)
		// UpdateStatusByIds 批量更新状态（核销/退还）
		UpdateStatusByIds(ctx context.Context, ids []int64, status int64) error
	}

	customUserCouponModel struct {
		*defaultUserCouponModel
	}
)

// NewUserCouponModel returns a model for the database table.
func NewUserCouponModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserCouponModel {
	return &customUserCouponModel{
		defaultUserCouponModel: newUserCouponModel(conn, c, opts...),
	}
}

// FindByIds 批量查询用户券。
func (m *customUserCouponModel) FindByIds(ctx context.Context, ids []int64) ([]*UserCoupon, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", userCouponRows, m.table, placeholders(len(ids)))
	args := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	var resp []*UserCoupon
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateStatusByIds 批量更新状态（核销/退还）。
func (m *customUserCouponModel) UpdateStatusByIds(ctx context.Context, ids []int64, status int64) error {
	if len(ids) == 0 {
		return nil
	}
	query := fmt.Sprintf("update %s set `status` = ? where `id` in (%s)", m.table, placeholders(len(ids)))
	args := make([]interface{}, 0, len(ids)+1)
	args = append(args, status)
	for _, id := range ids {
		args = append(args, id)
	}
	_, err := m.ExecNoCacheCtx(ctx, query, args...)
	return err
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
