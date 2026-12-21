package model

import (
	"context"
	"fmt"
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
		// FindByPage 分页查询课程（可选 name/category/status 过滤）
		FindByPage(ctx context.Context, pageNo, pageSize int, name string, category int64, status int) ([]*Course, error)
		// CountByCondition 按条件统计课程数
		CountByCondition(ctx context.Context, name string, category int64, status int) (int64, error)
		// FindIdsByName 按课程名称模糊查询 id 列表
		FindIdsByName(ctx context.Context, name string) ([]int64, error)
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

// buildCourseCondition 构造课程查询的 where 条件与参数。
func buildCourseCondition(name string, category int64, status int) (string, []any) {
	where := " where `deleted` = 0"
	args := make([]any, 0, 3)
	if name != "" {
		where += " and `name` like ?"
		args = append(args, "%"+name+"%")
	}
	if category > 0 {
		where += " and `first_cate_id` = ?"
		args = append(args, category)
	}
	if status > 0 {
		where += " and `status` = ?"
		args = append(args, status)
	}
	return where, args
}

// FindByPage 分页查询课程。
func (m *customCourseModel) FindByPage(ctx context.Context, pageNo, pageSize int, name string, category int64, status int) ([]*Course, error) {
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	where, args := buildCourseCondition(name, category, status)
	query := fmt.Sprintf("select %s from %s%s order by `id` desc limit ?,?", courseRows, m.table, where)
	args = append(args, (pageNo-1)*pageSize, pageSize)
	var resp []*Course
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计课程数。
func (m *customCourseModel) CountByCondition(ctx context.Context, name string, category int64, status int) (int64, error) {
	where, args := buildCourseCondition(name, category, status)
	query := fmt.Sprintf("select count(*) from %s%s", m.table, where)
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query, args...); err != nil {
		return 0, err
	}
	return total, nil
}

// FindIdsByName 按课程名称模糊查询 id 列表。
func (m *customCourseModel) FindIdsByName(ctx context.Context, name string) ([]int64, error) {
	var ids []int64
	var err error
	if name == "" {
		query := fmt.Sprintf("select `id` from %s where `deleted` = 0 order by `id` desc", m.table)
		err = m.QueryRowsNoCacheCtx(ctx, &ids, query)
	} else {
		query := fmt.Sprintf("select `id` from %s where `deleted` = 0 and `name` like ? order by `id` desc", m.table)
		err = m.QueryRowsNoCacheCtx(ctx, &ids, query, "%"+name+"%")
	}
	if err != nil {
		return nil, err
	}
	return ids, nil
}
