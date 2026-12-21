package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ LearningRecordModel = (*customLearningRecordModel)(nil)

type (
	// LearningRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLearningRecordModel.
	LearningRecordModel interface {
		learningRecordModel
	}

	customLearningRecordModel struct {
		*defaultLearningRecordModel
	}
)

// NewLearningRecordModel returns a model for the database table.
func NewLearningRecordModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) LearningRecordModel {
	return &customLearningRecordModel{
		defaultLearningRecordModel: newLearningRecordModel(conn, c, opts...),
	}
}
