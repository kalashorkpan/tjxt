// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateLearningPlansLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateLearningPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLearningPlansLogic {
	return &CreateLearningPlansLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CreateLearningPlans 创建学习计划，对齐 Java LearningLessonServiceImpl.createLearningPlan。
func (l *CreateLearningPlansLogic) CreateLearningPlans(req *types.LearningPlanDTO) error {
	userId := authctx.UserID(l.ctx)

	// 查询课表中的课程
	lesson, err := l.svcCtx.LearningLessonModel.FindByUserAndCourseId(l.ctx, userId, req.CourseId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("课程信息不存在")
		}
		return err
	}

	// 首次设计划（plan_status=0）则置为进行中
	firstPlan := lesson.PlanStatus == 0
	return l.svcCtx.LearningLessonModel.UpdateWeekFreq(l.ctx, lesson.Id, int64(req.WeekFreq), firstPlan)
}
