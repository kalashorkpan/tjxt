package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoteUserModel = (*customNoteUserModel)(nil)

type (
	// NoteUserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoteUserModel.
	NoteUserModel interface {
		noteUserModel
		// FindByNoteAndUser 按笔记 id + 用户 id 查询采集记录
		FindByNoteAndUser(ctx context.Context, noteId, userId int64) (*NoteUser, error)
		// DeleteByNoteAndUser 按笔记 id + 用户 id 删除采集记录
		DeleteByNoteAndUser(ctx context.Context, noteId, userId int64) error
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

// FindByNoteAndUser 按笔记 id + 用户 id 查询采集记录。
func (m *customNoteUserModel) FindByNoteAndUser(ctx context.Context, noteId, userId int64) (*NoteUser, error) {
	query := fmt.Sprintf("select %s from %s where `note_id` = ? and `user_id` = ? limit 1", noteUserRows, m.table)
	var resp NoteUser
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, noteId, userId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteByNoteAndUser 按笔记 id + 用户 id 删除采集记录。
func (m *customNoteUserModel) DeleteByNoteAndUser(ctx context.Context, noteId, userId int64) error {
	query := fmt.Sprintf("delete from %s where `note_id` = ? and `user_id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, noteId, userId)
	return err
}
