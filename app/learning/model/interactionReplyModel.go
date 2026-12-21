package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InteractionReplyModel = (*customInteractionReplyModel)(nil)

type (
	// InteractionReplyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInteractionReplyModel.
	InteractionReplyModel interface {
		interactionReplyModel
		// FindByQuestionPage 分页查询某问题的回答，按 id 正序
		FindByQuestionPage(ctx context.Context, questionId int64, offset, limit int64) ([]*InteractionReply, error)
		// CountByQuestion 统计某问题的回答数
		CountByQuestion(ctx context.Context, questionId int64) (int64, error)
		// UpdateHidden 更新回答隐藏状态
		UpdateHidden(ctx context.Context, id int64, hidden bool) error
	}

	customInteractionReplyModel struct {
		*defaultInteractionReplyModel
	}
)

// NewInteractionReplyModel returns a model for the database table.
func NewInteractionReplyModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) InteractionReplyModel {
	return &customInteractionReplyModel{
		defaultInteractionReplyModel: newInteractionReplyModel(conn, c, opts...),
	}
}

// FindByQuestionPage 分页查询某问题的回答，按 id 正序。
func (m *customInteractionReplyModel) FindByQuestionPage(ctx context.Context, questionId int64, offset, limit int64) ([]*InteractionReply, error) {
	query := fmt.Sprintf("select %s from %s where `question_id` = ? order by `id` asc limit ?, ?", interactionReplyRows, m.table)
	var resp []*InteractionReply
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, questionId, offset, limit); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByQuestion 统计某问题的回答数。
func (m *customInteractionReplyModel) CountByQuestion(ctx context.Context, questionId int64) (int64, error) {
	query := fmt.Sprintf("select count(*) from %s where `question_id` = ?", m.table)
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, questionId); err != nil {
		return 0, err
	}
	return count, nil
}

// UpdateHidden 更新回答隐藏状态。
func (m *customInteractionReplyModel) UpdateHidden(ctx context.Context, id int64, hidden bool) error {
	var hiddenVal int64
	if hidden {
		hiddenVal = 1
	}
	query := fmt.Sprintf("update %s set `hidden` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, hiddenVal, id)
	return err
}
