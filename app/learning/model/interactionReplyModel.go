package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InteractionReplyModel = (*customInteractionReplyModel)(nil)

type (
	// InteractionReplyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInteractionReplyModel.
	InteractionReplyModel interface {
		interactionReplyModel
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
