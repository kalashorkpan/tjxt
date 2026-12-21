package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PrivilegeModel = (*customPrivilegeModel)(nil)

type (
	// PrivilegeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPrivilegeModel.
	PrivilegeModel interface {
		privilegeModel
		// FindByPage 分页查询权限
		FindByPage(ctx context.Context, pageNo, pageSize int) ([]*Privilege, error)
		// Count 统计权限总数
		Count(ctx context.Context) (int64, error)
		// FindByMenuId 查询某菜单下的权限
		FindByMenuId(ctx context.Context, menuId int64) ([]*Privilege, error)
		// FindByMenuIds 批量查询多个菜单下的权限
		FindByMenuIds(ctx context.Context, menuIds []int64) ([]*Privilege, error)
		// FindByRoleId 查询某角色绑定的权限（通过 role_privilege 关联）
		FindByRoleId(ctx context.Context, roleId int64) ([]*Privilege, error)
	}

	customPrivilegeModel struct {
		*defaultPrivilegeModel
	}
)

// NewPrivilegeModel returns a model for the database table.
func NewPrivilegeModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PrivilegeModel {
	return &customPrivilegeModel{
		defaultPrivilegeModel: newPrivilegeModel(conn, c, opts...),
	}
}

// FindByPage 分页查询权限。
func (m *customPrivilegeModel) FindByPage(ctx context.Context, pageNo, pageSize int) ([]*Privilege, error) {
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize
	query := fmt.Sprintf("select %s from %s order by `id` asc limit ?,?", privilegeRows, m.table)
	var resp []*Privilege
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, offset, pageSize); err != nil {
		return nil, err
	}
	return resp, nil
}

// Count 统计权限总数。
func (m *customPrivilegeModel) Count(ctx context.Context) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s", m.table)
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query); err != nil {
		return 0, err
	}
	return total, nil
}

// FindByMenuId 查询某菜单下的权限。
func (m *customPrivilegeModel) FindByMenuId(ctx context.Context, menuId int64) ([]*Privilege, error) {
	query := fmt.Sprintf("select %s from %s where `menu_id` = ? order by `id` asc", privilegeRows, m.table)
	var resp []*Privilege
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, menuId); err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByMenuIds 批量查询多个菜单下的权限。
func (m *customPrivilegeModel) FindByMenuIds(ctx context.Context, menuIds []int64) ([]*Privilege, error) {
	if len(menuIds) == 0 {
		return nil, nil
	}
	args := make([]interface{}, 0, len(menuIds))
	for _, id := range menuIds {
		args = append(args, id)
	}
	query := fmt.Sprintf("select %s from %s where `menu_id` in (%s) order by `id` asc", privilegeRows, m.table, placeholders(len(menuIds)))
	var resp []*Privilege
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByRoleId 查询某角色绑定的权限（通过 role_privilege 关联）。
func (m *customPrivilegeModel) FindByRoleId(ctx context.Context, roleId int64) ([]*Privilege, error) {
	query := fmt.Sprintf("select p.* from %s p inner join %s rp on p.id = rp.privilege_id where rp.role_id = ? order by p.id asc", m.table, "role_privilege")
	var resp []*Privilege
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, roleId); err != nil {
		return nil, err
	}
	return resp, nil
}
