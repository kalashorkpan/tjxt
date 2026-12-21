package model

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ LearningRecordModel = (*customLearningRecordModel)(nil)

type (
	// LearningRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLearningRecordModel.
	LearningRecordModel interface {
		learningRecordModel
		// FindByLessonAndSection 按课表 id + 小节 id 查询学习记录
		FindByLessonAndSection(ctx context.Context, lessonId, sectionId int64) (*LearningRecord, error)
		// ListByLessonId 按课表 id 查询学习记录列表
		ListByLessonId(ctx context.Context, lessonId int64) ([]*LearningRecord, error)
		// UpdateMomentAndFinished 更新观看进度与完成状态
		UpdateMomentAndFinished(ctx context.Context, id int64, moment int64, finished bool, finishTime any) error
		// CountFinishedByWeek 统计本周已完成小节数（按 finish_time 区间）
		CountFinishedByWeek(ctx context.Context, userId int64, begin, end any) (int64, error)
		// CountLearnedSectionsByWeek 按课表统计本周已学习小节数
		CountLearnedSectionsByWeek(ctx context.Context, userId int64, begin, end any) (map[int64]int64, error)
	}

	customLearningRecordModel struct {
		*defaultLearningRecordModel
	}
)

// NewLearningRecordModel returns a model for the database table.
func NewLearningRecordModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) LearningRecordModel {
	return &customLearningRecordModel{
		defaultLearningRecordModel: newLearningRecordModel(conn, c, opts...),
	}
}

// FindByLessonAndSection 按课表 id + 小节 id 查询学习记录。
func (m *customLearningRecordModel) FindByLessonAndSection(ctx context.Context, lessonId, sectionId int64) (*LearningRecord, error) {
	query := "select " + learningRecordRows + " from " + m.table +
		" where `lesson_id` = ? and `section_id` = ? limit 1"
	var resp LearningRecord
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, lessonId, sectionId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListByLessonId 按课表 id 查询学习记录列表。
func (m *customLearningRecordModel) ListByLessonId(ctx context.Context, lessonId int64) ([]*LearningRecord, error) {
	query := "select " + learningRecordRows + " from " + m.table +
		" where `lesson_id` = ? order by `id` asc"
	var resp []*LearningRecord
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, lessonId); err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateMomentAndFinished 更新观看进度与完成状态。
func (m *customLearningRecordModel) UpdateMomentAndFinished(ctx context.Context, id int64, moment int64, finished bool, finishTime any) error {
	query := "update " + m.table + " set `moment` = ?, `finished` = ?, `finish_time` = ? where `id` = ?"
	_, err := m.ExecNoCacheCtx(ctx, query, moment, finished, finishTime, id)
	return err
}

// CountFinishedByWeek 统计本周已完成小节数。
func (m *customLearningRecordModel) CountFinishedByWeek(ctx context.Context, userId int64, begin, end any) (int64, error) {
	query := "select count(*) from " + m.table +
		" where `user_id` = ? and `finished` = 1 and `finish_time` > ? and `finish_time` < ?"
	var total int64
	if err := m.QueryRowsNoCacheCtx(ctx, &total, query, userId, begin, end); err != nil {
		return 0, err
	}
	return total, nil
}

// LearnedSectionCount 本周已学习小节统计行。
type LearnedSectionCount struct {
	LessonId int64 `db:"lesson_id"`
	Cnt      int64 `db:"cnt"`
}

// CountLearnedSectionsByWeek 按课表统计本周已学习小节数，返回 lesson_id → 数量。
func (m *customLearningRecordModel) CountLearnedSectionsByWeek(ctx context.Context, userId int64, begin, end any) (map[int64]int64, error) {
	query := "select `lesson_id`, count(*) as `cnt` from " + m.table +
		" where `user_id` = ? and `finished` = 1 and `finish_time` > ? and `finish_time` < ? " +
		" group by `lesson_id`"
	var rows []*LearnedSectionCount
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, userId, begin, end); err != nil {
		return nil, err
	}
	result := make(map[int64]int64, len(rows))
	for _, r := range rows {
		result[r.LessonId] = r.Cnt
	}
	return result, nil
}
