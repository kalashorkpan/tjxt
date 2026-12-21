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
		// ListByTeacherIds 按教师 id 列表查询课程讲师关系
		ListByTeacherIds(ctx context.Context, teacherIds []int64) ([]*CourseTeacher, error)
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

// ListByTeacherIds 按教师 id 列表查询课程讲师关系（未删除）。
func (m *customCourseTeacherModel) ListByTeacherIds(ctx context.Context, teacherIds []int64) ([]*CourseTeacher, error) {
	if len(teacherIds) == 0 {
		return []*CourseTeacher{}, nil
	}
	query := fmt.Sprintf("select %s from %s where `teacher_id` in (%s) and `deleted` = 0", courseTeacherRows, m.table, placeholders(len(teacherIds)))
	args := make([]interface{}, len(teacherIds))
	for i, id := range teacherIds {
		args[i] = id
	}
	var resp []*CourseTeacher
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
