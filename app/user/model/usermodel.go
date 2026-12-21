package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserModel = (*customUserModel)(nil)

type (
	// UserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserModel.
	UserModel interface {
		userModel
		// FindOneByCellPhone 根据手机号查询用户（不分类型）
		FindOneByCellPhone(ctx context.Context, cellPhone string) (*User, error)
		// FindOneByUsername 根据用户名查询用户（不分类型）
		FindOneByUsername(ctx context.Context, username string) (*User, error)
		// FindByIds 批量查询用户
		FindByIds(ctx context.Context, ids []int64) ([]*User, error)
	}

	customUserModel struct {
		*defaultUserModel
	}
)

// NewUserModel returns a model for the database table.
func NewUserModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserModel {
	return &customUserModel{
		defaultUserModel: newUserModel(conn, c, opts...),
	}
}

// FindOneByCellPhone 根据手机号查询用户（不分类型）
func (m *customUserModel) FindOneByCellPhone(ctx context.Context, cellPhone string) (*User, error) {
	query := fmt.Sprintf("select %s from %s where `cell_phone` = ? limit 1", userRows, m.table)
	var resp User
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, cellPhone)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// FindOneByUsername 根据用户名查询用户（不分类型）
func (m *customUserModel) FindOneByUsername(ctx context.Context, username string) (*User, error) {
	query := fmt.Sprintf("select %s from %s where `username` = ? limit 1", userRows, m.table)
	var resp User
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, username)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// FindByIds 批量查询用户。
func (m *customUserModel) FindByIds(ctx context.Context, ids []int64) ([]*User, error) {
	if len(ids) == 0 {
		return []*User{}, nil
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
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", userRows, m.table, placeholders)
	var resp []*User
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
