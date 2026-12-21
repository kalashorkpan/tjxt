package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseCataSubjectDraftModel = (*customCourseCataSubjectDraftModel)(nil)

type (
	// CourseCataSubjectDraftModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseCataSubjectDraftModel.
	CourseCataSubjectDraftModel interface {
		courseCataSubjectDraftModel
		// ListByCataIds 按小节 id 列表查询题目关系
		ListByCataIds(ctx context.Context, cataIds []int64) ([]*CourseCataSubjectDraft, error)
		// DeleteByCourseId 删除课程的所有小节题目关系
		DeleteByCourseId(ctx context.Context, courseId int64) error
	}

	customCourseCataSubjectDraftModel struct {
		*defaultCourseCataSubjectDraftModel
	}
)

// NewCourseCataSubjectDraftModel returns a model for the database table.
func NewCourseCataSubjectDraftModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseCataSubjectDraftModel {
	return &customCourseCataSubjectDraftModel{
		defaultCourseCataSubjectDraftModel: newCourseCataSubjectDraftModel(conn, c, opts...),
	}
}

// ListByCataIds 按小节 id 列表查询题目关系。
func (m *customCourseCataSubjectDraftModel) ListByCataIds(ctx context.Context, cataIds []int64) ([]*CourseCataSubjectDraft, error) {
	if len(cataIds) == 0 {
		return []*CourseCataSubjectDraft{}, nil
	}
	query := "select " + courseCataSubjectDraftRows + " from " + m.table + " where `cata_id` in (" +
		strings.TrimSuffix(strings.Repeat("?,", len(cataIds)), ",") + ")"
	args := make([]any, 0, len(cataIds))
	for _, id := range cataIds {
		args = append(args, id)
	}
	var resp []*CourseCataSubjectDraft
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByCourseId 删除课程的所有小节题目关系。
func (m *customCourseCataSubjectDraftModel) DeleteByCourseId(ctx context.Context, courseId int64) error {
	query := fmt.Sprintf("delete from %s where `course_id` = ?", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		return conn.ExecCtx(ctx, query, courseId)
	})
	return err
}
