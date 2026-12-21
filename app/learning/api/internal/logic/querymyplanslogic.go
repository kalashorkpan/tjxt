// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyPlansLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyPlansLogic {
	return &QueryMyPlansLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyPlans 查询我的学习计划，对齐 Java LearningLessonServiceImpl.queryMyPlans。
func (l *QueryMyPlansLogic) QueryMyPlans(req *types.PageQuery) (resp *types.LearningPlanPageVO, err error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	userId := authctx.UserID(l.ctx)

	// 1. 本周起始时间
	now := time.Now()
	begin := weekBegin(now)
	end := weekEnd(now)

	// 2. 本周已完成小节数
	weekFinished, err := l.svcCtx.LearningRecordModel.CountFinishedByWeek(l.ctx, userId, begin, end)
	if err != nil {
		return nil, err
	}
	// 3. 本周计划小节总数
	weekTotalPlan, err := l.svcCtx.LearningLessonModel.QueryTotalPlan(l.ctx, userId)
	if err != nil {
		return nil, err
	}

	// 4. 分页查询计划课表
	lessons, total, err := l.svcCtx.LearningLessonModel.FindMyPlansPage(l.ctx, userId, req.PageNo, req.PageSize)
	if err != nil {
		return nil, err
	}

	pages := (total + int64(req.PageSize) - 1) / int64(req.PageSize)
	result := &types.LearningPlanPageVO{
		WeekFinished:  int(weekFinished),
		WeekTotalPlan: int(weekTotalPlan),
	}
	if total == 0 {
		result.Total = 0
		result.Pages = 0
		result.List = []types.LearningPlanVO{}
		return result, nil
	}

	// 5. 查询课程信息
	courseIds := make([]int64, 0, len(lessons))
	for _, ls := range lessons {
		courseIds = append(courseIds, ls.CourseId)
	}
	cMap, err := queryCourseSimpleMap(l.ctx, l.svcCtx.CourseRpc, courseIds)
	if err != nil {
		return nil, err
	}

	// 6. 统计每个课程本周已学习小节数
	countMap, err := l.svcCtx.LearningRecordModel.CountLearnedSectionsByWeek(l.ctx, userId, begin, end)
	if err != nil {
		return nil, err
	}

	// 7. 组装 VO
	list := make([]types.LearningPlanVO, 0, len(lessons))
	for _, ls := range lessons {
		vo := types.LearningPlanVO{
			Id:                  ls.Id,
			CourseId:            ls.CourseId,
			LearnedSections:     int(ls.LearnedSections),
			WeekLearnedSections: int(countMap[ls.Id]),
		}
		if ls.WeekFreq.Valid {
			vo.WeekFreq = int(ls.WeekFreq.Int64)
		}
		if c, ok := cMap[ls.CourseId]; ok {
			vo.CourseName = c.GetName()
			vo.Sections = int(c.GetSectionNum())
		}
		list = append(list, vo)
	}

	result.Total = total
	result.Pages = pages
	result.List = list
	return result, nil
}

// weekBegin 本周起始时间（周一 00:00:00）。
func weekBegin(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	day := t.AddDate(0, 0, -(weekday - 1))
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, t.Location())
}

// weekEnd 本周结束时间（周日 23:59:59）。
func weekEnd(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	day := t.AddDate(0, 0, (7 - weekday))
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, t.Location())
}
