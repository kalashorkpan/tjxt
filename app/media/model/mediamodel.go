package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MediaModel = (*customMediaModel)(nil)

type (
	// MediaModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMediaModel.
	MediaModel interface {
		mediaModel
		// FindByPage 分页查询媒体（可选按关键字过滤 filename），按 id 倒序
		FindByPage(ctx context.Context, keyword string, offset, limit int64) ([]*Media, error)
		// CountByCondition 按条件统计媒体数
		CountByCondition(ctx context.Context, keyword string) (int64, error)
		// FindByFileId 按云端文件 id 查询媒体
		FindByFileId(ctx context.Context, fileId string) (*Media, error)
		// DeleteByIds 按 id 列表批量逻辑删除
		DeleteByIds(ctx context.Context, ids []int64) error
	}

	customMediaModel struct {
		*defaultMediaModel
	}
)

// NewMediaModel returns a model for the database table.
func NewMediaModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MediaModel {
	return &customMediaModel{
		defaultMediaModel: newMediaModel(conn, c, opts...),
	}
}

// FindByPage 分页查询媒体（可选按关键字过滤），按 id 倒序。
func (m *customMediaModel) FindByPage(ctx context.Context, keyword string, offset, limit int64) ([]*Media, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0", mediaRows, m.table)
	var args []interface{}
	if keyword != "" {
		query += " and `filename` like ?"
		args = append(args, "%"+keyword+"%")
	}
	query += " order by `id` desc limit ?, ?"
	args = append(args, offset, limit)
	var resp []*Media
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计媒体数。
func (m *customMediaModel) CountByCondition(ctx context.Context, keyword string) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `deleted` = 0", m.table)
	var args []interface{}
	if keyword != "" {
		query += " and `filename` like ?"
		args = append(args, "%"+keyword+"%")
	}
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}
	return count, nil
}

// FindByFileId 按云端文件 id 查询媒体。
func (m *customMediaModel) FindByFileId(ctx context.Context, fileId string) (*Media, error) {
	query := fmt.Sprintf("select %s from %s where `file_id` = ? and `deleted` = 0 limit 1", mediaRows, m.table)
	var resp Media
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, fileId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteByIds 按 id 列表批量逻辑删除。
func (m *customMediaModel) DeleteByIds(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	query := fmt.Sprintf("update %s set `deleted` = 1 where `id` in (%s)", m.table, placeholders(len(ids)))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	_, err := m.ExecNoCacheCtx(ctx, query, args...)
	return err
}
