package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsBoardModel = (*customPointsBoardModel)(nil)

type (
	// PointsBoardModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsBoardModel.
	PointsBoardModel interface {
		pointsBoardModel
		// FindTopN 查询积分榜前 N 名，按积分降序
		FindTopN(ctx context.Context, n int) ([]*PointsBoard, error)
	}

	customPointsBoardModel struct {
		*defaultPointsBoardModel
	}
)

// NewPointsBoardModel returns a model for the database table.
func NewPointsBoardModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PointsBoardModel {
	return &customPointsBoardModel{
		defaultPointsBoardModel: newPointsBoardModel(conn, c, opts...),
	}
}

// FindTopN 查询积分榜前 N 名，按积分降序。
func (m *customPointsBoardModel) FindTopN(ctx context.Context, n int) ([]*PointsBoard, error) {
	if n <= 0 {
		n = 10
	}
	query := fmt.Sprintf("select %s from %s order by `points` desc, `id` asc limit ?", pointsBoardRows, m.table)
	var resp []*PointsBoard
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, n); err != nil {
		return nil, err
	}
	return resp, nil
}
