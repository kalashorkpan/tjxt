package model

import (
	"context"
	"database/sql"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InterestsModel = (*customInterestsModel)(nil)

type (
	// InterestsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInterestsModel.
	InterestsModel interface {
		interestsModel
		// SaveOrUpdate 保存或更新用户兴趣（对齐 Java InterestsServiceImpl.saveInterests）。
		SaveOrUpdate(ctx context.Context, userId int64, interests string) error
	}

	customInterestsModel struct {
		*defaultInterestsModel
	}
)

// NewInterestsModel returns a model for the database table.
func NewInterestsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) InterestsModel {
	return &customInterestsModel{
		defaultInterestsModel: newInterestsModel(conn, c, opts...),
	}
}

// SaveOrUpdate 保存或更新用户兴趣。interests 为空串时删除该记录。
func (m *customInterestsModel) SaveOrUpdate(ctx context.Context, userId int64, interests string) error {
	if interests == "" {
		return m.Delete(ctx, userId)
	}

	// 尝试查询是否已存在
	_, err := m.FindOne(ctx, userId)
	if err == ErrNotFound {
		// 不存在则插入
		_, err = m.Insert(ctx, &Interests{
			Id:        userId,
			Interests: sql.NullString{String: interests, Valid: true},
		})
		return err
	}
	if err != nil {
		return err
	}
	// 已存在则更新
	return m.Update(ctx, &Interests{
		Id:        userId,
		Interests: sql.NullString{String: interests, Valid: true},
	})
}
