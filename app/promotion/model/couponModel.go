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
