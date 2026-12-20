package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RefundOrderModel = (*customRefundOrderModel)(nil)

type (
	// RefundOrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRefundOrderModel.
	RefundOrderModel interface {
		refundOrderModel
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
