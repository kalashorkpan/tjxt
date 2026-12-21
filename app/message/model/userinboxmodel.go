package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserInboxModel = (*customUserInboxModel)(nil)

type (
	// UserInboxModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserInboxModel.
	UserInboxModel interface {
		userInboxModel
		// FindByPage 分页查询用户收件箱（可选按已读/类型过滤），按 id 倒序
		FindByPage(ctx context.Context, userId int64, isRead *byte, typ int64, offset, limit int64) ([]*UserInbox, error)
		// CountByCondition 按条件统计用户收件箱数量
		CountByCondition(ctx context.Context, userId int64, isRead *byte, typ int64) (int64, error)
	}

	customUserInboxModel struct {
		*defaultUserInboxModel
	}
)

// NewUserInboxModel returns a model for the database table.
func NewUserInboxModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserInboxModel {
	return &customUserInboxModel{
		defaultUserInboxModel: newUserInboxModel(conn, c, opts...),
	}
}

// FindByPage 分页查询用户收件箱，按 id 倒序。
func (m *customUserInboxModel) FindByPage(ctx context.Context, userId int64, isRead *byte, typ int64, offset, limit int64) ([]*UserInbox, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ?", userInboxRows, m.table)
	args := []interface{}{userId}
	if isRead != nil {
		query += " and `is_read` = ?"
		args = append(args, *isRead)
	}
	if typ >= 0 {
		query += " and `type` = ?"
		args = append(args, typ)
	}
	query += " order by `id` desc limit ?, ?"
	args = append(args, offset, limit)
	var resp []*UserInbox
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计用户收件箱数量。
func (m *customUserInboxModel) CountByCondition(ctx context.Context, userId int64, isRead *byte, typ int64) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `user_id` = ?", m.table)
	args := []interface{}{userId}
	if isRead != nil {
		query += " and `is_read` = ?"
		args = append(args, *isRead)
	}
	if typ >= 0 {
		query += " and `type` = ?"
		args = append(args, typ)
	}
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}
	return count, nil
}
