package model

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RolePrivilegeModel = (*customRolePrivilegeModel)(nil)

type (
	// RolePrivilegeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRolePrivilegeModel.
	RolePrivilegeModel interface {
		rolePrivilegeModel
		// FindPrivilegeIdsByRole 查询角色绑定的权限 id
		FindPrivilegeIdsByRole(ctx context.Context, roleId int64) ([]int64, error)
		// DeleteByRole 删除角色的所有权限绑定
		DeleteByRole(ctx context.Context, roleId int64) error
	}

	customRolePrivilegeModel struct {
		*defaultRolePrivilegeModel
	}
)

// NewRolePrivilegeModel returns a model for the database table.
func NewRolePrivilegeModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) RolePrivilegeModel {
	return &customRolePrivilegeModel{
		defaultRolePrivilegeModel: newRolePrivilegeModel(conn, c, opts...),
	}
}

// FindPrivilegeIdsByRole 查询角色绑定的权限 id。
func (m *customRolePrivilegeModel) FindPrivilegeIdsByRole(ctx context.Context, roleId int64) ([]int64, error) {
	query := fmt.Sprintf("select `privilege_id` from %s where `role_id` = ?", m.table)
	var resp []int64
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, roleId); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByRole 删除角色的所有权限绑定。
func (m *customRolePrivilegeModel) DeleteByRole(ctx context.Context, roleId int64) error {
	query := fmt.Sprintf("delete from %s where `role_id` = ?", m.table)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		return conn.ExecCtx(ctx, query, roleId)
	})
	return err
}
