package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsBoardSeasonModel = (*customPointsBoardSeasonModel)(nil)

type (
	// PointsBoardSeasonModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsBoardSeasonModel.
	PointsBoardSeasonModel interface {
		pointsBoardSeasonModel
		// ListAll 查询全部赛季，按 id 正序
		ListAll(ctx context.Context) ([]*PointsBoardSeason, error)
	}

	customPointsBoardSeasonModel struct {
		*defaultPointsBoardSeasonModel
	}
)

// NewPointsBoardSeasonModel returns a model for the database table.
func NewPointsBoardSeasonModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PointsBoardSeasonModel {
	return &customPointsBoardSeasonModel{
		defaultPointsBoardSeasonModel: newPointsBoardSeasonModel(conn, c, opts...),
	}
}

// ListAll 查询全部赛季，按 id 正序。
func (m *customPointsBoardSeasonModel) ListAll(ctx context.Context) ([]*PointsBoardSeason, error) {
	query := fmt.Sprintf("select %s from %s order by `id` asc", pointsBoardSeasonRows, m.table)
	var resp []*PointsBoardSeason
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query); err != nil {
		return nil, err
	}
	return resp, nil
}
