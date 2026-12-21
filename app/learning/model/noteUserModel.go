package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoteUserModel = (*customNoteUserModel)(nil)

type (
	// NoteUserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoteUserModel.
	NoteUserModel interface {
		noteUserModel
	}

	customNoteUserModel struct {
		*defaultNoteUserModel
	}
)

// NewNoteUserModel returns a model for the database table.
func NewNoteUserModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) NoteUserModel {
	return &customNoteUserModel{
		defaultNoteUserModel: newNoteUserModel(conn, c, opts...),
	}
}
