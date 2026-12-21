package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoticeTemplateModel = (*customNoticeTemplateModel)(nil)

type (
	// NoticeTemplateModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoticeTemplateModel.
	NoticeTemplateModel interface {
		noticeTemplateModel
		// FindByPage 分页查询通知模板，按 id 倒序
		FindByPage(ctx context.Context, offset, limit int64) ([]*NoticeTemplate, error)
		// Count 统计通知模板数
		Count(ctx context.Context) (int64, error)
	}

	customNoticeTemplateModel struct {
		*defaultNoticeTemplateModel
	}
)

// NewNoticeTemplateModel returns a model for the database table.
func NewNoticeTemplateModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) NoticeTemplateModel {
	return &customNoticeTemplateModel{
		defaultNoticeTemplateModel: newNoticeTemplateModel(conn, c, opts...),
	}
}

// FindByPage 分页查询通知模板，按 id 倒序。
func (m *customNoticeTemplateModel) FindByPage(ctx context.Context, offset, limit int64) ([]*NoticeTemplate, error) {
	query := fmt.Sprintf("select %s from %s order by `id` desc limit ?, ?", noticeTemplateRows, m.table)
	var resp []*NoticeTemplate
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, offset, limit); err != nil {
		return nil, err
	}
	return resp, nil
}

// Count 统计通知模板数。
func (m *customNoticeTemplateModel) Count(ctx context.Context) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query); err != nil {
		return 0, err
	}
	return count, nil
}
