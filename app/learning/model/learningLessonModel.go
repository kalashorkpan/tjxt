package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ LearningLessonModel = (*customLearningLessonModel)(nil)

type (
	// LearningLessonModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLearningLessonModel.
	LearningLessonModel interface {
		learningLessonModel
	}

	customLearningLessonModel struct {
		*defaultLearningLessonModel
	}
)

// NewLearningLessonModel returns a model for the database table.
func NewLearningLessonModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) LearningLessonModel {
	return &customLearningLessonModel{
		defaultLearningLessonModel: newLearningLessonModel(conn, c, opts...),
	}
}
