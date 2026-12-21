package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseSubjectModel = (*customCourseSubjectModel)(nil)

type (
	// CourseSubjectModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseSubjectModel.
	CourseSubjectModel interface {
		courseSubjectModel
		// ListByCourseIds 按课程 id 列表查询课程题目关系
		ListByCourseIds(ctx context.Context, courseIds []int64) ([]*CourseSubject, error)
	}

	customCourseSubjectModel struct {
		*defaultCourseSubjectModel
	}
)

// NewCourseSubjectModel returns a model for the database table.
func NewCourseSubjectModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseSubjectModel {
	return &customCourseSubjectModel{
		defaultCourseSubjectModel: newCourseSubjectModel(conn, c, opts...),
	}
}

// ListByCourseIds 按课程 id 列表查询课程题目关系。
func (m *customCourseSubjectModel) ListByCourseIds(ctx context.Context, courseIds []int64) ([]*CourseSubject, error) {
	if len(courseIds) == 0 {
		return []*CourseSubject{}, nil
	}
	query := fmt.Sprintf("select %s from %s where `course_id` in (%s)", courseSubjectRows, m.table, placeholders(len(courseIds)))
	args := make([]interface{}, len(courseIds))
	for i, id := range courseIds {
		args[i] = id
	}
	var resp []*CourseSubject
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
