package model

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RoleMenuModel = (*customRoleMenuModel)(nil)

type (
	// RoleMenuModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRoleMenuModel.
	RoleMenuModel interface {
		roleMenuModel
		// FindMenuIdsByRole 查询角色绑定的菜单 id
		FindMenuIdsByRole(ctx context.Context, roleId int64) ([]int64, error)
		// DeleteByRole 删除角色的所有菜单绑定
		DeleteByRole(ctx context.Context, roleId int64) error
	}

	customRoleMenuModel struct {
		*defaultRoleMenuModel
	}
)

// NewRoleMenuModel returns a model for the database table.
func NewRoleMenuModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) RoleMenuModel {
	return &customRoleMenuModel{
		defaultRoleMenuModel: newRoleMenuModel(conn, c, opts...),
	}
}

// FindMenuIdsByRole 查询角色绑定的菜单 id。
func (m *customRoleMenuModel) FindMenuIdsByRole(ctx context.Context, roleId int64) ([]int64, error) {
	query := fmt.Sprintf("select `menu_id` from %s where `role_id` = ?", m.table)
	var resp []int64
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, roleId); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByRole 删除角色的所有菜单绑定。
func (m *customRoleMenuModel) DeleteByRole(ctx context.Context, roleId int64) error {
	query := fmt.Sprintf("delete from %s where `role_id` = ?", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		return conn.ExecCtx(ctx, query, roleId)
	})
	return err
}
