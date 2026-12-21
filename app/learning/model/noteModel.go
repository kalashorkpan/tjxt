package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoteModel = (*customNoteModel)(nil)

type (
	// NoteModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoteModel.
	NoteModel interface {
		noteModel
		// FindByPage 分页查询笔记（可选按课程/关键字过滤，user 端不含隐藏笔记），按 id 倒序
		FindByPage(ctx context.Context, userId int64, courseId int64, keyword string, admin bool, offset, limit int64) ([]*Note, error)
		// CountByCondition 按条件统计笔记数
		CountByCondition(ctx context.Context, userId int64, courseId int64, keyword string, admin bool) (int64, error)
		// UpdateHidden 更新笔记隐藏状态
		UpdateHidden(ctx context.Context, id int64, hidden bool) error
		// FindByUserAndCourse 按用户+课程查询笔记（用于判断是否已采集）
		FindByUserAndCourse(ctx context.Context, userId, courseId int64) (*Note, error)
	}

	customNoteModel struct {
		*defaultNoteModel
	}
)

// NewNoteModel returns a model for the database table.
func NewNoteModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) NoteModel {
	return &customNoteModel{
		defaultNoteModel: newNoteModel(conn, c, opts...),
	}
}

// FindByPage 分页查询笔记，按 id 倒序。
func (m *customNoteModel) FindByPage(ctx context.Context, userId int64, courseId int64, keyword string, admin bool, offset, limit int64) ([]*Note, error) {
	query := fmt.Sprintf("select %s from %s where 1=1", noteRows, m.table)
	var args []interface{}
	if !admin {
		query += " and `hidden` = 0"
	}
	if userId > 0 {
		query += " and `user_id` = ?"
		args = append(args, userId)
	}
	if courseId > 0 {
		query += " and `course_id` = ?"
		args = append(args, courseId)
	}
	if keyword != "" {
		query += " and `content` like ?"
		args = append(args, "%"+keyword+"%")
	}
	query += " order by `id` desc limit ?, ?"
	args = append(args, offset, limit)
	var resp []*Note
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByCondition 按条件统计笔记数。
func (m *customNoteModel) CountByCondition(ctx context.Context, userId int64, courseId int64, keyword string, admin bool) (int64, error) {
	query := "select count(*) from " + m.table + " where 1=1"
	var args []interface{}
	if !admin {
		query += " and `hidden` = 0"
	}
	if userId > 0 {
		query += " and `user_id` = ?"
		args = append(args, userId)
	}
	if courseId > 0 {
		query += " and `course_id` = ?"
		args = append(args, courseId)
	}
	if keyword != "" {
		query += " and `content` like ?"
		args = append(args, "%"+keyword+"%")
	}
	var count int64
	if err := m.QueryRowNoCacheCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}
	return count, nil
}

// UpdateHidden 更新笔记隐藏状态。
func (m *customNoteModel) UpdateHidden(ctx context.Context, id int64, hidden bool) error {
	var hiddenVal int64
	if hidden {
		hiddenVal = 1
	}
	query := fmt.Sprintf("update %s set `hidden` = ? where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, hiddenVal, id)
	return err
}

// FindByUserAndCourse 按用户+课程查询笔记。
func (m *customNoteModel) FindByUserAndCourse(ctx context.Context, userId, courseId int64) (*Note, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `course_id` = ? limit 1", noteRows, m.table)
	var resp Note
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, userId, courseId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
