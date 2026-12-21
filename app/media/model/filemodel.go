package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ FileModel = (*customFileModel)(nil)

type (
	// FileModel is an interface to be customized, add more methods here,
	// and implement the added methods in customFileModel.
	FileModel interface {
		fileModel
		// FindByKey 按云端文件 key 查询文件
		FindByKey(ctx context.Context, key string) (*File, error)
	}

	customFileModel struct {
		*defaultFileModel
	}
)

// NewFileModel returns a model for the database table.
func NewFileModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) FileModel {
	return &customFileModel{
		defaultFileModel: newFileModel(conn, c, opts...),
	}
}

// FindByKey 按云端文件 key 查询文件。
func (m *customFileModel) FindByKey(ctx context.Context, key string) (*File, error) {
	query := fmt.Sprintf("select %s from %s where `key` = ? and `deleted` = 0 limit 1", fileRows, m.table)
	var resp File
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, key)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// placeholders 生成 n 个逗号分隔的 "?" 占位符。
func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}
