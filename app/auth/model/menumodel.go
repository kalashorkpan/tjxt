package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MenuModel = (*customMenuModel)(nil)

type (
	// MenuModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMenuModel.
	MenuModel interface {
		menuModel
		// FindByParent 查询指定父节点下的菜单
		FindByParent(ctx context.Context, parentId int64) ([]*Menu, error)
		// ListAll 查询所有未删除菜单（按优先级排序）
		ListAll(ctx context.Context) ([]*Menu, error)
		// FindByRoleId 查询某角色绑定的菜单（通过 role_menu 关联）
		FindByRoleId(ctx context.Context, roleId int64) ([]*Menu, error)
		// FindByParentIds 批量查询多个父节点下的菜单
		FindByParentIds(ctx context.Context, parentIds []int64) ([]*Menu, error)
	}

	customMenuModel struct {
		*defaultMenuModel
	}
)

// NewMenuModel returns a model for the database table.
func NewMenuModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MenuModel {
	return &customMenuModel{
		defaultMenuModel: newMenuModel(conn, c, opts...),
	}
}

// FindByParent 查询指定父节点下的未删除菜单。
func (m *customMenuModel) FindByParent(ctx context.Context, parentId int64) ([]*Menu, error) {
	query := fmt.Sprintf("select %s from %s where `parent_id` = ? and `deleted` = 0 order by `priority` asc", menuRows, m.table)
	var resp []*Menu
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, parentId); err != nil {
		return nil, err
	}
	return resp, nil
}

// ListAll 查询所有未删除菜单。
func (m *customMenuModel) ListAll(ctx context.Context) ([]*Menu, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0 order by `priority` asc", menuRows, m.table)
	var resp []*Menu
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query); err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByRoleId 查询某角色绑定的菜单（通过 role_menu 关联），过滤未删除。
func (m *customMenuModel) FindByRoleId(ctx context.Context, roleId int64) ([]*Menu, error) {
	query := fmt.Sprintf("select m.* from %s m inner join %s rm on m.id = rm.menu_id where rm.role_id = ? and m.deleted = 0 order by m.priority asc", m.table, "role_menu")
	var resp []*Menu
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, roleId); err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByParentIds 批量查询多个父节点下的菜单。
func (m *customMenuModel) FindByParentIds(ctx context.Context, parentIds []int64) ([]*Menu, error) {
	if len(parentIds) == 0 {
		return nil, nil
	}
	args := make([]interface{}, 0, len(parentIds))
	for _, id := range parentIds {
		args = append(args, id)
	}
	query := fmt.Sprintf("select %s from %s where `parent_id` in (%s) and `deleted` = 0 order by `priority` asc", menuRows, m.table, placeholders(len(parentIds)))
	var resp []*Menu
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}
