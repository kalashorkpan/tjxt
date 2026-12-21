package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CategoryModel = (*customCategoryModel)(nil)

type (
	// CategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCategoryModel.
	CategoryModel interface {
		categoryModel
		// ListAllByStatus 查询指定状态的分类（status<=0 表示不过滤），按优先级升序、id 倒序
		ListAllByStatus(ctx context.Context, status int64) ([]*Category, error)
		// ListByIds 按 id 列表查询分类
		ListByIds(ctx context.Context, ids []int64) ([]*Category, error)
		// ListByLevel 按分类级别查询分类（level<=0 表示不过滤），按优先级升序
		ListByLevel(ctx context.Context, level int64) ([]*Category, error)
	}

	customCategoryModel struct {
		*defaultCategoryModel
	}
)

// NewCategoryModel returns a model for the database table.
func NewCategoryModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CategoryModel {
	return &customCategoryModel{
		defaultCategoryModel: newCategoryModel(conn, c, opts...),
	}
}

// ListAllByStatus 查询指定状态的分类，按优先级升序、id 倒序。
func (m *customCategoryModel) ListAllByStatus(ctx context.Context, status int64) ([]*Category, error) {
	query := fmt.Sprintf("select %s from %s", categoryRows, m.table)
	args := make([]any, 0, 1)
	if status > 0 {
		query += " where `status` = ?"
		args = append(args, status)
	}
	query += " order by `priority` asc, `id` desc"

	var resp []*Category
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ListByIds 按 id 列表查询分类。
func (m *customCategoryModel) ListByIds(ctx context.Context, ids []int64) ([]*Category, error) {
	if len(ids) == 0 {
		return []*Category{}, nil
	}
	placeholders := ""
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args = append(args, id)
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", categoryRows, m.table, placeholders)

	var resp []*Category
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ListByLevel 按分类级别查询分类（level<=0 表示不过滤），按优先级升序、id 倒序。
func (m *customCategoryModel) ListByLevel(ctx context.Context, level int64) ([]*Category, error) {
	query := fmt.Sprintf("select %s from %s", categoryRows, m.table)
	args := make([]any, 0, 1)
	if level > 0 {
		query += " where `level` = ?"
		args = append(args, level)
	}
	query += " order by `priority` asc, `id` desc"

	var resp []*Category
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
