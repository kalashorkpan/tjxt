package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MessageTemplateModel = (*customMessageTemplateModel)(nil)

type (
	// MessageTemplateModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessageTemplateModel.
	MessageTemplateModel interface {
		messageTemplateModel
		// FindByPage 分页查询短信模板，按 id 倒序
		FindByPage(ctx context.Context, offset, limit int64) ([]*MessageTemplate, error)
		// Count 统计短信模板数
		Count(ctx context.Context) (int64, error)
	}

	customMessageTemplateModel struct {
		*defaultMessageTemplateModel
	}
)

// NewMessageTemplateModel returns a model for the database table.
func NewMessageTemplateModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MessageTemplateModel {
	return &customMessageTemplateModel{
		defaultMessageTemplateModel: newMessageTemplateModel(conn, c, opts...),
	}
}

// FindByPage 分页查询短信模板，按 id 倒序。
func (m *customMessageTemplateModel) FindByPage(ctx context.Context, offset, limit int64) ([]*MessageTemplate, error) {
	query := fmt.Sprintf("select %s from %s order by `id` desc limit ?, ?", messageTemplateRows, m.table)
	var resp []*MessageTemplate
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, offset, limit); err != nil {
		return nil, err
	}
	return resp, nil
}

// Count 统计短信模板数。
func (m *customMessageTemplateModel) Count(ctx context.Context) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query); err != nil {
		return 0, err
	}
	return count, nil
}
