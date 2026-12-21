package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsBoardSeasonModel = (*customPointsBoardSeasonModel)(nil)

type (
	// PointsBoardSeasonModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsBoardSeasonModel.
	PointsBoardSeasonModel interface {
		pointsBoardSeasonModel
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
