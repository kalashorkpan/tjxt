package model

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ LearningLessonModel = (*customLearningLessonModel)(nil)

type (
	// LearningLessonModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLearningLessonModel.
	LearningLessonModel interface {
		learningLessonModel
		// FindByUserAndCourseId 按用户 id + 课程 id 查询课表
		FindByUserAndCourseId(ctx context.Context, userId, courseId int64) (*LearningLesson, error)
		// FindByCourseId 按课程 id 查询课表（取第一条）
		FindByCourseId(ctx context.Context, courseId int64) (*LearningLesson, error)
		// FindMyLessonsPage 分页查询我的课表，按 latest_learn_time 降序
		FindMyLessonsPage(ctx context.Context, userId int64, pageNo, pageSize int) ([]*LearningLesson, int64, error)
		// FindMyCurrentLesson 查询正在学习的课程（status=1），按 latest_learn_time 降序取第一条
		FindMyCurrentLesson(ctx context.Context, userId int64) (*LearningLesson, error)
		// CountByUserId 统计用户课表课程数
		CountByUserId(ctx context.Context, userId int64) (int64, error)
		// CountByCourseId 统计课程学习人数（status in 0,1,2）
		CountByCourseId(ctx context.Context, courseId int64) (int64, error)
		// FindMyPlansPage 分页查询学习计划（plan_status=1 且 status in 0,1）
		FindMyPlansPage(ctx context.Context, userId int64, pageNo, pageSize int) ([]*LearningLesson, int64, error)
		// IncrementLearnedSections 已学习小节数 +1，并根据是否全部学完更新状态
		IncrementLearnedSections(ctx context.Context, id int64, allLearned bool) error
		// UpdateWeekFreq 更新学习计划频率（首次设计划时置 plan_status=1）
		UpdateWeekFreq(ctx context.Context, id int64, weekFreq int64, firstPlan bool) error
		// DeleteByUserAndCourseId 按用户 id + 课程 id 删除课表
		DeleteByUserAndCourseId(ctx context.Context, userId, courseId int64) error
		// QueryTotalPlan 统计用户本周计划学习小节总数（sum week_freq）
		QueryTotalPlan(ctx context.Context, userId int64) (int64, error)
		// InsertBatch 批量插入课表记录（事务）
		InsertBatch(ctx context.Context, lessons []*LearningLesson) error
	}

	customLearningLessonModel struct {
		*defaultLearningLessonModel
	}
)

// NewLearningLessonModel returns a model for the database table.
func NewLearningLessonModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) LearningLessonModel {
	return &customLearningLessonModel{
		defaultLearningLessonModel: newLearningLessonModel(conn, c, opts...),
	}
}

// FindByUserAndCourseId 按用户 id + 课程 id 查询课表。
func (m *customLearningLessonModel) FindByUserAndCourseId(ctx context.Context, userId, courseId int64) (*LearningLesson, error) {
	query := "select " + learningLessonRows + " from " + m.table +
		" where `user_id` = ? and `course_id` = ? limit 1"
	var resp LearningLesson
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, userId, courseId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// FindByCourseId 按课程 id 查询课表（取第一条）。
func (m *customLearningLessonModel) FindByCourseId(ctx context.Context, courseId int64) (*LearningLesson, error) {
	query := "select " + learningLessonRows + " from " + m.table +
		" where `course_id` = ? limit 1"
	var resp LearningLesson
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, courseId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// FindMyLessonsPage 分页查询我的课表。
func (m *customLearningLessonModel) FindMyLessonsPage(ctx context.Context, userId int64, pageNo, pageSize int) ([]*LearningLesson, int64, error) {
	countQuery := "select count(*) from " + m.table + " where `user_id` = ?"
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, userId); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*LearningLesson{}, 0, nil
	}

	offset := (pageNo - 1) * pageSize
	query := "select " + learningLessonRows + " from " + m.table +
		" where `user_id` = ? order by `latest_learn_time` desc limit ? offset ?"
	var resp []*LearningLesson
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId, pageSize, offset); err != nil {
		return nil, 0, err
	}
	return resp, total, nil
}

// FindMyCurrentLesson 查询正在学习的课程。
func (m *customLearningLessonModel) FindMyCurrentLesson(ctx context.Context, userId int64) (*LearningLesson, error) {
	query := "select " + learningLessonRows + " from " + m.table +
		" where `user_id` = ? and `status` = 1 order by `latest_learn_time` desc limit 1"
	var resp LearningLesson
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, userId)
	if err == sqlx.ErrNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CountByUserId 统计用户课表课程数。
func (m *customLearningLessonModel) CountByUserId(ctx context.Context, userId int64) (int64, error) {
	query := "select count(*) from " + m.table + " where `user_id` = ?"
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query, userId); err != nil {
		return 0, err
	}
	return total, nil
}

// CountByCourseId 统计课程学习人数。
func (m *customLearningLessonModel) CountByCourseId(ctx context.Context, courseId int64) (int64, error) {
	query := "select count(*) from " + m.table + " where `course_id` = ? and `status` in (0, 1, 2)"
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query, courseId); err != nil {
		return 0, err
	}
	return total, nil
}

// FindMyPlansPage 分页查询学习计划。
func (m *customLearningLessonModel) FindMyPlansPage(ctx context.Context, userId int64, pageNo, pageSize int) ([]*LearningLesson, int64, error) {
	countQuery := "select count(*) from " + m.table +
		" where `user_id` = ? and `plan_status` = 1 and `status` in (0, 1)"
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, userId); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*LearningLesson{}, 0, nil
	}

	offset := (pageNo - 1) * pageSize
	query := "select " + learningLessonRows + " from " + m.table +
		" where `user_id` = ? and `plan_status` = 1 and `status` in (0, 1) " +
		" order by `latest_learn_time` desc limit ? offset ?"
	var resp []*LearningLesson
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId, pageSize, offset); err != nil {
		return nil, 0, err
	}
	return resp, total, nil
}

// IncrementLearnedSections 已学习小节数 +1，并根据是否全部学完更新状态。
func (m *customLearningLessonModel) IncrementLearnedSections(ctx context.Context, id int64, allLearned bool) error {
	var query string
	if allLearned {
		query = "update " + m.table + " set `learned_sections` = `learned_sections` + 1, `status` = 2 where `id` = ?"
	} else {
		query = "update " + m.table + " set `learned_sections` = `learned_sections` + 1, `status` = 1 where `id` = ?"
	}
	_, err := m.ExecNoCacheCtx(ctx, query, id)
	return err
}

// UpdateWeekFreq 更新学习计划频率。
func (m *customLearningLessonModel) UpdateWeekFreq(ctx context.Context, id int64, weekFreq int64, firstPlan bool) error {
	var query string
	if firstPlan {
		query = "update " + m.table + " set `week_freq` = ?, `plan_status` = 1 where `id` = ?"
	} else {
		query = "update " + m.table + " set `week_freq` = ? where `id` = ?"
	}
	_, err := m.ExecNoCacheCtx(ctx, query, weekFreq, id)
	return err
}

// DeleteByUserAndCourseId 按用户 id + 课程 id 删除课表。
func (m *customLearningLessonModel) DeleteByUserAndCourseId(ctx context.Context, userId, courseId int64) error {
	query := "delete from " + m.table + " where `user_id` = ? and `course_id` = ?"
	_, err := m.ExecNoCacheCtx(ctx, query, userId, courseId)
	return err
}

// QueryTotalPlan 统计用户本周计划学习小节总数（sum week_freq）。
func (m *customLearningLessonModel) QueryTotalPlan(ctx context.Context, userId int64) (int64, error) {
	query := "select coalesce(sum(`week_freq`), 0) from " + m.table +
		" where `user_id` = ? and `plan_status` = 1"
	var total int64
	if err := m.QueryRowNoCacheCtx(ctx, &total, query, userId); err != nil {
		return 0, err
	}
	return total, nil
}

// InsertBatch 批量插入课表记录（事务）。
func (m *customLearningLessonModel) InsertBatch(ctx context.Context, lessons []*LearningLesson) error {
	if len(lessons) == 0 {
		return nil
	}
	return m.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		for _, l := range lessons {
			query := "insert into " + m.table + " (" + learningLessonRowsExpectAutoSet + ") values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
			if _, err := session.ExecCtx(ctx, query, l.Id, l.UserId, l.CourseId, l.Status, l.WeekFreq, l.PlanStatus, l.LearnedSections, l.LatestSectionId, l.LatestLearnTime, l.ExpireTime); err != nil {
				return err
			}
		}
		return nil
	})
}
