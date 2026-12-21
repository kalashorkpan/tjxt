package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ SmsThirdPlatformModel = (*customSmsThirdPlatformModel)(nil)

type (
	// SmsThirdPlatformModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSmsThirdPlatformModel.
	SmsThirdPlatformModel interface {
		smsThirdPlatformModel
		// FindByPage 分页查询短信平台，按优先级升序（数字越小优先级越高）
		FindByPage(ctx context.Context, offset, limit int64) ([]*SmsThirdPlatform, error)
		// Count 统计短信平台数
		Count(ctx context.Context) (int64, error)
	}

	customSmsThirdPlatformModel struct {
		*defaultSmsThirdPlatformModel
	}
)

// NewSmsThirdPlatformModel returns a model for the database table.
func NewSmsThirdPlatformModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) SmsThirdPlatformModel {
	return &customSmsThirdPlatformModel{
		defaultSmsThirdPlatformModel: newSmsThirdPlatformModel(conn, c, opts...),
	}
}

// FindByPage 分页查询短信平台，按优先级升序。
func (m *customSmsThirdPlatformModel) FindByPage(ctx context.Context, offset, limit int64) ([]*SmsThirdPlatform, error) {
	query := fmt.Sprintf("select %s from %s order by `priority` asc, `id` asc limit ?, ?", smsThirdPlatformRows, m.table)
	var resp []*SmsThirdPlatform
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, offset, limit); err != nil {
		return nil, err
	}
	return resp, nil
}

// Count 统计短信平台数。
func (m *customSmsThirdPlatformModel) Count(ctx context.Context) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query); err != nil {
		return 0, err
	}
	return count, nil
}
