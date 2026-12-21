package model

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PointsRecordModel = (*customPointsRecordModel)(nil)

type (
	// PointsRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPointsRecordModel.
	PointsRecordModel interface {
		pointsRecordModel
		// SumPointsByUserAndType 按用户+类型统计积分（type<=0 表示全部类型）
		SumPointsByUserAndType(ctx context.Context, userId, typ int64) (int64, error)
		// CountByUserAndTypeSince 统计用户某类型自指定时间以来的记录数（用于签到去重）
		CountByUserAndTypeSince(ctx context.Context, userId, typ int64, since time.Time) (int64, error)
		// ListByUserAndTypeSince 查询用户某类型自指定时间以来的记录（用于今日积分明细）
		ListByUserAndTypeSince(ctx context.Context, userId int64, since time.Time) ([]*PointsRecord, error)
	}

	customPointsRecordModel struct {
		*defaultPointsRecordModel
	}
)

// NewPointsRecordModel returns a model for the database table.
func NewPointsRecordModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PointsRecordModel {
	return &customPointsRecordModel{
		defaultPointsRecordModel: newPointsRecordModel(conn, c, opts...),
	}
}

// SumPointsByUserAndType 按用户+类型统计积分。
func (m *customPointsRecordModel) SumPointsByUserAndType(ctx context.Context, userId, typ int64) (int64, error) {
	query := fmt.Sprintf("select coalesce(sum(`points`), 0) from %s where `user_id` = ?", m.table)
	args := []interface{}{userId}
	if typ > 0 {
		query += " and `type` = ?"
		args = append(args, typ)
	}
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query, args...); err != nil {
		return 0, err
	}
	return total, nil
}

// CountByUserAndTypeSince 统计用户某类型自指定时间以来的记录数。
func (m *customPointsRecordModel) CountByUserAndTypeSince(ctx context.Context, userId, typ int64, since time.Time) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `user_id` = ? and `type` = ? and `create_time` >= ?", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, userId, typ, since); err != nil {
		return 0, err
	}
	return count, nil
}

// ListByUserAndTypeSince 查询用户自指定时间以来的积分记录。
func (m *customPointsRecordModel) ListByUserAndTypeSince(ctx context.Context, userId int64, since time.Time) ([]*PointsRecord, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `create_time` >= ? order by `id` asc", pointsRecordRows, m.table)
	var resp []*PointsRecord
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId, since); err != nil {
		return nil, err
	}
	return resp, nil
}
