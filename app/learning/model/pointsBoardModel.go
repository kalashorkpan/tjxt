package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsBoardModel = (*customPointsBoardModel)(nil)

type (
	// PointsBoardModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsBoardModel.
	PointsBoardModel interface {
		pointsBoardModel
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
