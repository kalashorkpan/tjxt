package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserDetailModel = (*customUserDetailModel)(nil)

type (
	// UserDetailModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserDetailModel.
	UserDetailModel interface {
		userDetailModel
		// FindByIds 批量查询用户详情
		FindByIds(ctx context.Context, ids []int64) ([]*UserDetail, error)
	}

	customUserDetailModel struct {
		*defaultUserDetailModel
	}
)

// NewUserDetailModel returns a model for the database table.
func NewUserDetailModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserDetailModel {
	return &customUserDetailModel{
		defaultUserDetailModel: newUserDetailModel(conn, c, opts...),
	}
}

// FindByIds 批量查询用户详情。
func (m *customUserDetailModel) FindByIds(ctx context.Context, ids []int64) ([]*UserDetail, error) {
	if len(ids) == 0 {
		return []*UserDetail{}, nil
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
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", userDetailRows, m.table, placeholders)
	var resp []*UserDetail
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
