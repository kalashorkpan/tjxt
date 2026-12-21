package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AccountRoleModel = (*customAccountRoleModel)(nil)

type (
	// AccountRoleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAccountRoleModel.
	AccountRoleModel interface {
		accountRoleModel
		// FindRoleIdsByAccount 查询账号绑定的角色 id
		FindRoleIdsByAccount(ctx context.Context, accountId int64) ([]int64, error)
	}

	customAccountRoleModel struct {
		*defaultAccountRoleModel
	}
)

// NewAccountRoleModel returns a model for the database table.
func NewAccountRoleModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) AccountRoleModel {
	return &customAccountRoleModel{
		defaultAccountRoleModel: newAccountRoleModel(conn, c, opts...),
	}
}

// FindRoleIdsByAccount 查询账号绑定的角色 id。
func (m *customAccountRoleModel) FindRoleIdsByAccount(ctx context.Context, accountId int64) ([]int64, error) {
	query := fmt.Sprintf("select `role_id` from %s where `account_id` = ?", m.table)
	var resp []int64
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, accountId); err != nil {
		return nil, err
	}
	return resp, nil
}
