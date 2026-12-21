package model

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// CategoryRow 分类基本信息行。
type CategoryRow struct {
	Id   int64  `db:"id"`
	Name string `db:"name"`
}

// CategoryQueryModel 分类查询模型，直连 course 库 category 表（方案A）。
// 对齐 Java CategoryCache.queryCategoryByIds。
type CategoryQueryModel struct {
	conn sqlx.SqlConn
}

// NewCategoryQueryModel 创建分类查询模型。conn 指向 course 库。
func NewCategoryQueryModel(conn sqlx.SqlConn) *CategoryQueryModel {
	return &CategoryQueryModel{conn: conn}
}

// QueryByIds 按 id 列表查询分类（保持 id 顺序）。
func (q *CategoryQueryModel) QueryByIds(ctx context.Context, ids []int64) ([]*CategoryRow, error) {
	if len(ids) == 0 {
		return []*CategoryRow{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	query := "SELECT `id`, `name` FROM `category` WHERE `deleted` = 0 AND `id` IN (" + placeholders + ")"

	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	var rows []*CategoryRow
	if err := q.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
