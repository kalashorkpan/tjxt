package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InteractionQuestionModel = (*customInteractionQuestionModel)(nil)

type (
	// InteractionQuestionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInteractionQuestionModel.
	InteractionQuestionModel interface {
		interactionQuestionModel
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
