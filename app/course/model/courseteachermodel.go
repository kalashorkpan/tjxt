package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseTeacherModel = (*customCourseTeacherModel)(nil)

type (
	// CourseTeacherModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseTeacherModel.
	CourseTeacherModel interface {
		courseTeacherModel
		// ListByCourseId 按课程 id 查询课程讲师关系
		ListByCourseId(ctx context.Context, courseId int64) ([]*CourseTeacher, error)
	}

	customCourseTeacherModel struct {
		*defaultCourseTeacherModel
	}
)

// NewCourseTeacherModel returns a model for the database table.
func NewCourseTeacherModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseTeacherModel {
	return &customCourseTeacherModel{
		defaultCourseTeacherModel: newCourseTeacherModel(conn, c, opts...),
	}
}

// ListByCourseId 按课程 id 查询课程讲师关系。
func (m *customCourseTeacherModel) ListByCourseId(ctx context.Context, courseId int64) ([]*CourseTeacher, error) {
	query := fmt.Sprintf("select %s from %s where `course_id` = ? and `deleted` = 0 order by `c_index` asc", courseTeacherRows, m.table)
	var resp []*CourseTeacher
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, courseId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
