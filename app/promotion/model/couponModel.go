package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CouponModel = (*customCouponModel)(nil)

type (
	// CouponModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCouponModel.
	CouponModel interface {
		couponModel
		// IncrUsedNum 更新已使用数量（delta 为增减量：核销 +1，退还 -1）
		IncrUsedNum(ctx context.Context, couponIds []int64, delta int64) error
		// FindByIds 批量查询优惠券模板
		FindByIds(ctx context.Context, ids []int64) ([]*Coupon, error)
	}

	customCouponModel struct {
		*defaultCouponModel
	}
)

// NewCouponModel returns a model for the database table.
func NewCouponModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CouponModel {
	return &customCouponModel{
		defaultCouponModel: newCouponModel(conn, c, opts...),
	}
}

// IncrUsedNum 更新已使用数量（delta 为增减量：核销 +1，退还 -1）。
func (m *customCouponModel) IncrUsedNum(ctx context.Context, couponIds []int64, delta int64) error {
	if len(couponIds) == 0 {
		return nil
	}
	query := fmt.Sprintf("update %s set `used_num` = `used_num` + ? where `id` in (%s)", m.table, placeholders(len(couponIds)))
	args := make([]interface{}, 0, len(couponIds)+1)
	args = append(args, delta)
	for _, id := range couponIds {
		args = append(args, id)
	}
	_, err := m.ExecNoCacheCtx(ctx, query, args...)
	return err
}

// FindByIds 批量查询优惠券模板。
func (m *customCouponModel) FindByIds(ctx context.Context, ids []int64) ([]*Coupon, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", couponRows, m.table, placeholders(len(ids)))
	args := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	var resp []*Coupon
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
