package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ QuestionModel = (*customQuestionModel)(nil)

type (
	// QuestionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customQuestionModel.
	QuestionModel interface {
		questionModel
		// FindByIds 按 id 列表查询题目
		FindByIds(ctx context.Context, ids []int64) ([]*Question, error)
		// FindScoresByIds 按 id 列表查询题目分数，返回 id -> score
		FindScoresByIds(ctx context.Context, ids []int64) (map[int64]int64, error)
		// CountByCreaters 按创建者（教师）统计题目数，返回 creater -> 数量
		CountByCreaters(ctx context.Context) (map[int64]int64, error)
		// FindByPage 分页查询题目（可选按关键字/分类过滤），按 id 倒序
		FindByPage(ctx context.Context, keyword string, subjectId int64, offset, limit int64) ([]*Question, error)
		// CountByCondition 按条件统计题目数
		CountByCondition(ctx context.Context, keyword string, subjectId int64) (int64, error)
		// FindByName 按题干查询题目（用于名称唯一性校验）
		FindByName(ctx context.Context, name string) (*Question, error)
	}

	customQuestionModel struct {
		*defaultQuestionModel
	}
)

// NewQuestionModel returns a model for the database table.
func NewQuestionModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) QuestionModel {
	return &customQuestionModel{
		defaultQuestionModel: newQuestionModel(conn, c, opts...),
	}
}

// FindByIds 按 id 列表查询题目。
func (m *customQuestionModel) FindByIds(ctx context.Context, ids []int64) ([]*Question, error) {
	if len(ids) == 0 {
		return []*Question{}, nil
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", questionRows, m.table, placeholders(len(ids)))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	var resp []*Question
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// scoreRow 分数查询行。
type scoreRow struct {
	Id    int64 `db:"id"`
	Score int64 `db:"score"`
}

// FindScoresByIds 按 id 列表查询题目分数。
func (m *customQuestionModel) FindScoresByIds(ctx context.Context, ids []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	query := fmt.Sprintf("select `id`, `score` from %s where `id` in (%s)", m.table, placeholders(len(ids)))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	var rows []*scoreRow
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.Id] = r.Score
	}
	return result, nil
}

// createrCountRow 创建者统计行。
type createrCountRow struct {
	Creater int64 `db:"creater"`
	Cnt     int64 `db:"cnt"`
}

// CountByCreaters 按创建者（教师）统计题目数。
func (m *customQuestionModel) CountByCreaters(ctx context.Context) (map[int64]int64, error) {
	query := fmt.Sprintf("select `creater`, count(*) as `cnt` from %s group by `creater`", m.table)
	var rows []*createrCountRow
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query); err != nil {
		return nil, err
	}
	result := make(map[int64]int64, len(rows))
	for _, r := range rows {
		result[r.Creater] = r.Cnt
	}
	return result, nil
}

// placeholders 生成 n 个逗号分隔的 "?" 占位符。
func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// FindByPage 分页查询题目（可选按关键字/分类过滤），按 id 倒序。
func (m *customQuestionModel) FindByPage(ctx context.Context, keyword string, subjectId int64, offset, limit int64) ([]*Question, error) {
	var query string
	var args []interface{}
	cond := ""
	if keyword != "" {
		cond += " and `name` like ?"
		args = append(args, "%"+keyword+"%")
	}
	if subjectId > 0 {
		cond += " and (`cate_id1` = ? or `cate_id2` = ? or `cate_id3` = ?)"
		args = append(args, subjectId, subjectId, subjectId)
	}
	query = fmt.Sprintf("select %s from %s where 1=1%s order by `id` desc limit ?, ?", questionRows, m.table, cond)
	args = append(args, offset, limit)
	var resp []*Question
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计题目数。
func (m *customQuestionModel) CountByCondition(ctx context.Context, keyword string, subjectId int64) (int64, error) {
	var query string
	var args []interface{}
	cond := ""
	if keyword != "" {
		cond += " and `name` like ?"
		args = append(args, "%"+keyword+"%")
	}
	if subjectId > 0 {
		cond += " and (`cate_id1` = ? or `cate_id2` = ? or `cate_id3` = ?)"
		args = append(args, subjectId, subjectId, subjectId)
	}
	query = fmt.Sprintf("select count(*) from %s where 1=1%s", m.table, cond)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}
	return count, nil
}

// FindByName 按题干查询题目。
func (m *customQuestionModel) FindByName(ctx context.Context, name string) (*Question, error) {
	query := fmt.Sprintf("select %s from %s where `name` = ? limit 1", questionRows, m.table)
	var resp Question
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, name)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
