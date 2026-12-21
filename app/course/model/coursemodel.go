package model

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CourseModel = (*customCourseModel)(nil)

type (
	// CourseModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCourseModel.
	CourseModel interface {
		courseModel
		// FindCategoryIdListWithCourse 查询所有存在课程的分类 id 列表（去重）
		FindCategoryIdListWithCourse(ctx context.Context) ([]int64, error)
		// FindByIds 按 id 列表查询课程
		FindByIds(ctx context.Context, ids []int64) ([]*Course, error)
	}

	customCourseModel struct {
		*defaultCourseModel
	}
)

// NewCourseModel returns a model for the database table.
func NewCourseModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CourseModel {
	return &customCourseModel{
		defaultCourseModel: newCourseModel(conn, c, opts...),
	}
}

// FindCategoryIdListWithCourse 查询所有存在课程的分类 id 列表（去重，含一/二/三级分类）。
// 对齐 Java CourseServiceImpl.getCategoryIdListWithCourse。
func (m *customCourseModel) FindCategoryIdListWithCourse(ctx context.Context) ([]int64, error) {
	query := "select distinct `first_cate_id` from " + m.table + " where `deleted` = 0 " +
		"union select distinct `second_cate_id` from " + m.table + " where `deleted` = 0 " +
		"union select distinct `third_cate_id` from " + m.table + " where `deleted` = 0"

	var ids []int64
	err := m.QueryRowsNoCacheCtx(ctx, &ids, query)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// FindByIds 按 id 列表查询课程（未删除）。
func (m *customCourseModel) FindByIds(ctx context.Context, ids []int64) ([]*Course, error) {
	if len(ids) == 0 {
		return []*Course{}, nil
	}
	query := "select " + courseRows + " from " + m.table + " where `deleted` = 0 and `id` in (" +
		strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") + ")"

	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	var resp []*Course
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
