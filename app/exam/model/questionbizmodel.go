package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ QuestionBizModel = (*customQuestionBizModel)(nil)

type (
	// QuestionBizModel is an interface to be customized, add more methods here,
	// and implement the added methods in customQuestionBizModel.
	QuestionBizModel interface {
		questionBizModel
		// FindByBizIds 按业务 id 列表查询题目关联
		FindByBizIds(ctx context.Context, bizIds []int64) ([]*QuestionBiz, error)
		// FindScoresByBizIds 按业务 id 列表查询题目分数（join question），返回 biz_id -> score
		FindScoresByBizIds(ctx context.Context, bizIds []int64) (map[int64]int64, error)
		// InsertBatch 批量插入题目业务关联
		InsertBatch(ctx context.Context, items []*QuestionBiz) error
	}

	customQuestionBizModel struct {
		*defaultQuestionBizModel
	}
)

// NewQuestionBizModel returns a model for the database table.
func NewQuestionBizModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) QuestionBizModel {
	return &customQuestionBizModel{
		defaultQuestionBizModel: newQuestionBizModel(conn, c, opts...),
	}
}

// FindByBizIds 按业务 id 列表查询题目关联。
func (m *customQuestionBizModel) FindByBizIds(ctx context.Context, bizIds []int64) ([]*QuestionBiz, error) {
	if len(bizIds) == 0 {
		return []*QuestionBiz{}, nil
	}
	query := fmt.Sprintf("select %s from %s where `biz_id` in (%s)", questionBizRows, m.table, placeholders(len(bizIds)))
	args := make([]interface{}, len(bizIds))
	for i, id := range bizIds {
		args[i] = id
	}
	var resp []*QuestionBiz
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// bizScoreRow 业务 id 对应的题目分数行。
type bizScoreRow struct {
	BizId int64 `db:"biz_id"`
	Score int64 `db:"score"`
}

// FindScoresByBizIds 按业务 id 列表查询题目分数（join question），返回 biz_id -> score。
func (m *customQuestionBizModel) FindScoresByBizIds(ctx context.Context, bizIds []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(bizIds))
	if len(bizIds) == 0 {
		return result, nil
	}
	query := fmt.Sprintf(
		"select qb.`biz_id`, q.`score` from %s qb join `question` q on qb.`question_id` = q.`id` where qb.`biz_id` in (%s)",
		m.table, placeholders(len(bizIds)))
	args := make([]interface{}, len(bizIds))
	for i, id := range bizIds {
		args[i] = id
	}
	var rows []*bizScoreRow
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.BizId] = r.Score
	}
	return result, nil
}

// InsertBatch 批量插入题目业务关联（id 自增）。
func (m *customQuestionBizModel) InsertBatch(ctx context.Context, items []*QuestionBiz) error {
	if len(items) == 0 {
		return nil
	}
	return m.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		for _, it := range items {
			query := fmt.Sprintf("insert into %s (%s) values (?, ?)", m.table, questionBizRowsExpectAutoSet)
			if _, err := session.ExecCtx(ctx, query, it.BizId, it.QuestionId); err != nil {
				return err
			}
		}
		return nil
	})
}
