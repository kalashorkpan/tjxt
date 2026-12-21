package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoticeTaskModel = (*customNoticeTaskModel)(nil)

type (
	// NoticeTaskModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoticeTaskModel.
	NoticeTaskModel interface {
		noticeTaskModel
		// FindByPage 分页查询公告任务，按 id 倒序
		FindByPage(ctx context.Context, offset, limit int64) ([]*NoticeTask, error)
		// Count 统计公告任务数
		Count(ctx context.Context) (int64, error)
	}

	customNoticeTaskModel struct {
		*defaultNoticeTaskModel
	}
)

// NewNoticeTaskModel returns a model for the database table.
func NewNoticeTaskModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) NoticeTaskModel {
	return &customNoticeTaskModel{
		defaultNoticeTaskModel: newNoticeTaskModel(conn, c, opts...),
	}
}

// FindByPage 分页查询公告任务，按 id 倒序。
func (m *customNoticeTaskModel) FindByPage(ctx context.Context, offset, limit int64) ([]*NoticeTask, error) {
	query := fmt.Sprintf("select %s from %s order by `id` desc limit ?, ?", noticeTaskRows, m.table)
	var resp []*NoticeTask
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, offset, limit); err != nil {
		return nil, err
	}
	return resp, nil
}

// Count 统计公告任务数。
func (m *customNoticeTaskModel) Count(ctx context.Context) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query); err != nil {
		return 0, err
	}
	return count, nil
}
