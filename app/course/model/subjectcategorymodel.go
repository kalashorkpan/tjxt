package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ SubjectCategoryModel = (*customSubjectCategoryModel)(nil)

type (
	// SubjectCategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSubjectCategoryModel.
	SubjectCategoryModel interface {
		subjectCategoryModel
	}

	customSubjectCategoryModel struct {
		*defaultSubjectCategoryModel
	}
)

// NewSubjectCategoryModel returns a model for the database table.
func NewSubjectCategoryModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) SubjectCategoryModel {
	return &customSubjectCategoryModel{
		defaultSubjectCategoryModel: newSubjectCategoryModel(conn, c, opts...),
	}
}
