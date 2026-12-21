package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// CouponScope 优惠券作用范围信息。
type CouponScope struct {
	Id       int64 `db:"id"`        // id
	Type     int64 `db:"type"`      // 范围限定类型：1-分类，2-课程
	CouponId int64 `db:"coupon_id"` // 优惠券id
	BizId    int64 `db:"biz_id"`    // 优惠券作用范围的业务id，例如分类id、课程id
}

var couponScopeRows = strings.Join([]string{"`id`", "`type`", "`coupon_id`", "`biz_id`"}, ",")

var _ CouponScopeModel = (*customCouponScopeModel)(nil)

type (
	// CouponScopeModel is an interface to be customized.
	CouponScopeModel interface {
		// FindByCouponId 查询优惠券的作用范围
		FindByCouponId(ctx context.Context, couponId int64) ([]*CouponScope, error)
	}

	customCouponScopeModel struct {
		conn  sqlx.SqlConn
		table string
	}
)

// NewCouponScopeModel returns a model for the database table.
func NewCouponScopeModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CouponScopeModel {
	return &customCouponScopeModel{
		conn:  conn,
		table: "`coupon_scope`",
	}
}

// FindByCouponId 查询优惠券的作用范围。
func (m *customCouponScopeModel) FindByCouponId(ctx context.Context, couponId int64) ([]*CouponScope, error) {
	query := fmt.Sprintf("select %s from %s where `coupon_id` = ?", couponScopeRows, m.table)
	var resp []*CouponScope
	err := m.conn.QueryRowsCtx(ctx, &resp, query, couponId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
