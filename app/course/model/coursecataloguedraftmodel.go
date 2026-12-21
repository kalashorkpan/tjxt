package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseCatalogueDraftModel = (*customCourseCatalogueDraftModel)(nil)

type (
	// CourseCatalogueDraftModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseCatalogueDraftModel.
	CourseCatalogueDraftModel interface {
		courseCatalogueDraftModel
		// ListByCourseId 按课程 id 查询草稿目录
		ListByCourseId(ctx context.Context, courseId int64) ([]*CourseCatalogueDraft, error)
		// FindByIds 按 id 列表查询
		FindByIds(ctx context.Context, ids []int64) ([]*CourseCatalogueDraft, error)
		// DeleteByCourseId 删除课程的所有草稿目录（逻辑删除）
		DeleteByCourseId(ctx context.Context, courseId int64) error
	}

	customCourseCatalogueDraftModel struct {
		*defaultCourseCatalogueDraftModel
	}
)

// NewCourseCatalogueDraftModel returns a model for the database table.
func NewCourseCatalogueDraftModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseCatalogueDraftModel {
	return &customCourseCatalogueDraftModel{
		defaultCourseCatalogueDraftModel: newCourseCatalogueDraftModel(conn, c, opts...),
	}
}

// ListByCourseId 按课程 id 查询草稿目录。
func (m *customCourseCatalogueDraftModel) ListByCourseId(ctx context.Context, courseId int64) ([]*CourseCatalogueDraft, error) {
	query := fmt.Sprintf("select %s from %s where `course_id` = ? and `deleted` = 0 order by `c_index` asc, `id` asc", courseCatalogueDraftRows, m.table)
	var resp []*CourseCatalogueDraft
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, courseId); err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByIds 按 id 列表查询草稿目录。
func (m *customCourseCatalogueDraftModel) FindByIds(ctx context.Context, ids []int64) ([]*CourseCatalogueDraft, error) {
	if len(ids) == 0 {
		return []*CourseCatalogueDraft{}, nil
	}
	query := "select " + courseCatalogueDraftRows + " from " + m.table + " where `deleted` = 0 and `id` in (" +
		strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") + ")"
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	var resp []*CourseCatalogueDraft
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByCourseId 删除课程的所有草稿目录（逻辑删除）。
func (m *customCourseCatalogueDraftModel) DeleteByCourseId(ctx context.Context, courseId int64) error {
	query := fmt.Sprintf("update %s set `deleted` = 1 where `course_id` = ?", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		return conn.ExecCtx(ctx, query, courseId)
	})
	return err
}
