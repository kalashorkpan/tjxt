package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsRecordModel = (*customPointsRecordModel)(nil)

type (
	// PointsRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsRecordModel.
	PointsRecordModel interface {
		pointsRecordModel
	}

	customPointsRecordModel struct {
		*defaultPointsRecordModel
	}
)

// NewPointsRecordModel returns a model for the database table.
func NewPointsRecordModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PointsRecordModel {
	return &customPointsRecordModel{
		defaultPointsRecordModel: newPointsRecordModel(conn, c, opts...),
	}
}
