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
