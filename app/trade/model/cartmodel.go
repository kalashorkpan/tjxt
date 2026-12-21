package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CartModel = (*customCartModel)(nil)

type (
	// CartModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCartModel.
	CartModel interface {
		cartModel
		// ListByUserId 按用户查询购物车
		ListByUserId(ctx context.Context, userId int64) ([]*Cart, error)
		// DeleteByUserAndCourseIds 按用户 + 课程 ids 删除购物车
		DeleteByUserAndCourseIds(ctx context.Context, userId int64, courseIds []int64) error
		// FindByUserAndCourseId 查用户某课程是否已在购物车
		FindByUserAndCourseId(ctx context.Context, userId, courseId int64) (*Cart, error)
	}

	customCartModel struct {
		*defaultCartModel
	}
)

// NewCartModel returns a model for the database table.
func NewCartModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CartModel {
	return &customCartModel{
		defaultCartModel: newCartModel(conn, c, opts...),
	}
}

// ListByUserId 按用户查询购物车。
func (m *customCartModel) ListByUserId(ctx context.Context, userId int64) ([]*Cart, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `create_time` desc", cartRows, m.table)
	var resp []*Cart
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteByUserAndCourseIds 按用户 + 课程 ids 删除购物车。
func (m *customCartModel) DeleteByUserAndCourseIds(ctx context.Context, userId int64, courseIds []int64) error {
	if len(courseIds) == 0 {
		return nil
	}
	query := fmt.Sprintf("delete from %s where `user_id` = ? and `course_id` in (%s)", m.table, placeholders(len(courseIds)))
	args := make([]interface{}, 0, len(courseIds)+1)
	args = append(args, userId)
	for _, id := range courseIds {
		args = append(args, id)
	}
	_, err := m.ExecNoCacheCtx(ctx, query, args...)
	return err
}

// FindByUserAndCourseId 查用户某课程是否已在购物车。
func (m *customCartModel) FindByUserAndCourseId(ctx context.Context, userId, courseId int64) (*Cart, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `course_id` = ? limit 1", cartRows, m.table)
	var resp Cart
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, userId, courseId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &resp, nil
}
