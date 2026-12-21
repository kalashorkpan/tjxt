package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InteractionQuestionModel = (*customInteractionQuestionModel)(nil)

type (
	// InteractionQuestionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInteractionQuestionModel.
	InteractionQuestionModel interface {
		interactionQuestionModel
		// FindByPage 分页查询问题（可选按关键字/是否只看自己/课程过滤），按 id 倒序
		FindByPage(ctx context.Context, keyword string, userId int64, onlyMine bool, courseId int64, offset, limit int64) ([]*InteractionQuestion, error)
		// CountByCondition 按条件统计问题数
		CountByCondition(ctx context.Context, keyword string, userId int64, onlyMine bool, courseId int64) (int64, error)
		// UpdateHidden 更新问题隐藏状态
		UpdateHidden(ctx context.Context, id int64, hidden bool) error
	}

	customInteractionQuestionModel struct {
		*defaultInteractionQuestionModel
	}
)

// NewInteractionQuestionModel returns a model for the database table.
func NewInteractionQuestionModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) InteractionQuestionModel {
	return &customInteractionQuestionModel{
		defaultInteractionQuestionModel: newInteractionQuestionModel(conn, c, opts...),
	}
}

// buildQuestionCond 构建问题查询条件。
func buildQuestionCond(keyword string, userId int64, onlyMine bool, courseId int64) (string, []interface{}) {
	cond := " where 1=1"
	var args []interface{}
	if keyword != "" {
		cond += " and `title` like ?"
		args = append(args, "%"+keyword+"%")
	}
	if onlyMine && userId > 0 {
		cond += " and `user_id` = ?"
		args = append(args, userId)
	}
	if courseId > 0 {
		cond += " and `course_id` = ?"
		args = append(args, courseId)
	}
	return cond, args
}

// FindByPage 分页查询问题，按 id 倒序。
func (m *customInteractionQuestionModel) FindByPage(ctx context.Context, keyword string, userId int64, onlyMine bool, courseId int64, offset, limit int64) ([]*InteractionQuestion, error) {
	cond, args := buildQuestionCond(keyword, userId, onlyMine, courseId)
	query := fmt.Sprintf("select %s from %s%s order by `id` desc limit ?, ?", interactionQuestionRows, m.table, cond)
	args = append(args, offset, limit)
	var resp []*InteractionQuestion
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计问题数。
func (m *customInteractionQuestionModel) CountByCondition(ctx context.Context, keyword string, userId int64, onlyMine bool, courseId int64) (int64, error) {
	cond, args := buildQuestionCond(keyword, userId, onlyMine, courseId)
	query := fmt.Sprintf("select count(*) from %s%s", m.table, cond)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}
	return count, nil
}

// UpdateHidden 更新问题隐藏状态。
func (m *customInteractionQuestionModel) UpdateHidden(ctx context.Context, id int64, hidden bool) error {
	var hiddenVal int64
	if hidden {
		hiddenVal = 1
	}
	query := fmt.Sprintf("update %s set `hidden` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, hiddenVal, id)
	return err
}
