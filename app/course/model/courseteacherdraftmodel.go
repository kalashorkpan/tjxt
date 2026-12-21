package model

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseTeacherDraftModel = (*customCourseTeacherDraftModel)(nil)

type (
	// CourseTeacherDraftModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseTeacherDraftModel.
	CourseTeacherDraftModel interface {
		courseTeacherDraftModel
		// ListByCourseId 按课程 id 查询讲师关系
		ListByCourseId(ctx context.Context, courseId int64) ([]*CourseTeacherDraft, error)
		// DeleteByCourseId 删除课程的所有讲师关系（逻辑删除）
		DeleteByCourseId(ctx context.Context, courseId int64) error
	}

	customCourseTeacherDraftModel struct {
		*defaultCourseTeacherDraftModel
	}
)

// NewCourseTeacherDraftModel returns a model for the database table.
func NewCourseTeacherDraftModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseTeacherDraftModel {
	return &customCourseTeacherDraftModel{
		defaultCourseTeacherDraftModel: newCourseTeacherDraftModel(conn, c, opts...),
	}
}

// ListByCourseId 按课程 id 查询讲师关系。
func (m *customCourseTeacherDraftModel) ListByCourseId(ctx context.Context, courseId int64) ([]*CourseTeacherDraft, error) {
	query := fmt.Sprintf("select %s from %s where `course_id` = ? and `deleted` = 0 order by `c_index` asc", courseTeacherDraftRows, m.table)
	var resp []*CourseTeacherDraft
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, courseId); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByCourseId 删除课程的所有讲师关系（逻辑删除）。
func (m *customCourseTeacherDraftModel) DeleteByCourseId(ctx context.Context, courseId int64) error {
	query := fmt.Sprintf("update %s set `deleted` = 1 where `course_id` = ?", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		return conn.ExecCtx(ctx, query, courseId)
	})
	return err
}
