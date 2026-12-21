package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseCatalogueModel = (*customCourseCatalogueModel)(nil)

type (
	// CourseCatalogueModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseCatalogueModel.
	CourseCatalogueModel interface {
		courseCatalogueModel
		// ListByCourseId 按课程 id 查询课程目录（章+节+测试），按 c_index 升序
		ListByCourseId(ctx context.Context, courseId int64) ([]*CourseCatalogue, error)
		// FindByIds 按 id 列表查询目录
		FindByIds(ctx context.Context, ids []int64) ([]*CourseCatalogue, error)
	}

	customCourseCatalogueModel struct {
		*defaultCourseCatalogueModel
	}
)

// NewCourseCatalogueModel returns a model for the database table.
func NewCourseCatalogueModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseCatalogueModel {
	return &customCourseCatalogueModel{
		defaultCourseCatalogueModel: newCourseCatalogueModel(conn, c, opts...),
	}
}

// ListByCourseId 按课程 id 查询课程目录。
func (m *customCourseCatalogueModel) ListByCourseId(ctx context.Context, courseId int64) ([]*CourseCatalogue, error) {
	query := fmt.Sprintf("select %s from %s where `course_id` = ? and `deleted` = 0 order by `c_index` asc, `id` asc", courseCatalogueRows, m.table)
	var resp []*CourseCatalogue
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, courseId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByIds 按 id 列表查询目录（未删除）。
func (m *customCourseCatalogueModel) FindByIds(ctx context.Context, ids []int64) ([]*CourseCatalogue, error) {
	if len(ids) == 0 {
		return []*CourseCatalogue{}, nil
	}
	query := "select " + courseCatalogueRows + " from " + m.table + " where `deleted` = 0 and `id` in (" +
		strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") + ")"

	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	var resp []*CourseCatalogue
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
