// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/course/rpc/client/courseservice"
	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	sectionTypeVideo = 1 // 视频
	sectionTypeExam  = 2 // 考试
)

type AddLearningRecordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddLearningRecordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddLearningRecordLogic {
	return &AddLearningRecordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddLearningRecord 提交学习记录，对齐 Java LearningRecordServiceImpl.addLearningRecord。
// 视频：查旧记录 → 不存在则新增；存在则判断是否首次完成（moment*2 >= duration）→ 更新。
// 考试：直接新增 finished=true。
// 有新完成的小节 → 更新课表进度。
func (l *AddLearningRecordLogic) AddLearningRecord(req *types.LearningRecordFormDTO) error {
	userId := authctx.UserID(l.ctx)

	var finished bool
	if req.SectionType == sectionTypeVideo {
		f, err := l.handleVideoRecord(userId, req)
		if err != nil {
			return err
		}
		finished = f
	} else {
		// 考试记录：直接完成
		if err := l.handleExamRecord(userId, req); err != nil {
			return err
		}
		finished = true
	}

	if !finished {
		return nil
	}

	// 处理课表进度更新
	return l.handleLearningLessonsChanges(req)
}

// handleVideoRecord 处理视频记录。
func (l *AddLearningRecordLogic) handleVideoRecord(userId int64, req *types.LearningRecordFormDTO) (bool, error) {
	// 1. 查旧记录
	old, err := l.svcCtx.LearningRecordModel.FindByLessonAndSection(l.ctx, req.LessonId, req.SectionId)
	if err != nil && err != model.ErrNotFound {
		return false, err
	}

	// 2. 不存在则新增
	if old == nil {
		record := &model.LearningRecord{
			Id:        snowflake.Next(),
			LessonId:  req.LessonId,
			SectionId: req.SectionId,
			UserId:    userId,
			Moment:    sql.NullInt64{Int64: int64(req.Moment), Valid: true},
			Finished:  0,
		}
		if _, err := l.svcCtx.LearningRecordModel.Insert(l.ctx, record); err != nil {
			return false, errcode.ErrDbSave
		}
		return false, nil
	}

	// 3. 判断是否是第一次完成
	finished := old.Finished == 0 && req.Moment*2 >= req.Duration
	if !finished {
		// 未完成，更新观看进度
		return false, l.svcCtx.LearningRecordModel.UpdateMomentAndFinished(l.ctx, old.Id, int64(req.Moment), old.Finished == 1, nil)
	}

	// 4. 更新为完成
	now := time.Now()
	return true, l.svcCtx.LearningRecordModel.UpdateMomentAndFinished(l.ctx, old.Id, int64(req.Moment), true, now)
}

// handleExamRecord 处理考试记录（直接完成）。
func (l *AddLearningRecordLogic) handleExamRecord(userId int64, req *types.LearningRecordFormDTO) error {
	now := time.Now()
	record := &model.LearningRecord{
		Id:         snowflake.Next(),
		LessonId:   req.LessonId,
		SectionId:  req.SectionId,
		UserId:     userId,
		Moment:     sql.NullInt64{Int64: int64(req.Moment), Valid: true},
		Finished:   1,
		FinishTime: sql.NullTime{Time: now, Valid: true},
	}
	if _, err := l.svcCtx.LearningRecordModel.Insert(l.ctx, record); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}

// handleLearningLessonsChanges 更新课表学习进度，对齐 Java handleLearningLessonsChanges。
func (l *AddLearningRecordLogic) handleLearningLessonsChanges(req *types.LearningRecordFormDTO) error {
	// 1. 查询课表
	lesson, err := l.svcCtx.LearningLessonModel.FindOne(l.ctx, req.LessonId)
	if err != nil {
		return errcode.New("课程不存在，无法更新数据")
	}

	// 2. 查询课程信息，判断是否全部学完
	cInfo, err := l.svcCtx.CourseRpc.GetCourseInfoById(l.ctx, &courseservice.GetCourseInfoByIdReq{Id: lesson.CourseId})
	if err != nil || cInfo == nil {
		return errcode.New("课程不存在，无法更新数据")
	}

	allLearned := lesson.LearnedSections+1 >= cInfo.GetSectionNum()

	// 3. 更新课表
	return l.svcCtx.LearningLessonModel.IncrementLearnedSections(l.ctx, lesson.Id, allLearned)
}
