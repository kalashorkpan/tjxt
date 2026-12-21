package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PayChannelModel = (*customPayChannelModel)(nil)

type (
	// PayChannelModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPayChannelModel.
	PayChannelModel interface {
		payChannelModel
		// ListAllEnabled 查询所有使用中的支付渠道，按优先级升序
		ListAllEnabled(ctx context.Context) ([]*PayChannel, error)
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

// ListAllEnabled 查询所有使用中的支付渠道。
func (m *customPayChannelModel) ListAllEnabled(ctx context.Context) ([]*PayChannel, error) {
	query := fmt.Sprintf("select %s from %s where `status` = 1 order by `channel_priority` asc", payChannelRows, m.table)
	var resp []*PayChannel
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
