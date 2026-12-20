package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PayChannelModel = (*customPayChannelModel)(nil)

type (
	// PayChannelModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPayChannelModel.
	PayChannelModel interface {
		payChannelModel
	}

	customPayChannelModel struct {
		*defaultPayChannelModel
	}
)

// NewPayChannelModel returns a model for the database table.
func NewPayChannelModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PayChannelModel {
	return &customPayChannelModel{
		defaultPayChannelModel: newPayChannelModel(conn, c, opts...),
	}
}
