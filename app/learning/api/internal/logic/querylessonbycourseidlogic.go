// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryLessonByCourseIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryLessonByCourseIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLessonByCourseIdLogic {
	return &QueryLessonByCourseIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryLessonByCourseId 查询指定课程信息，对齐 Java LearningLessonServiceImpl.queryLessonByCourseId。
func (l *QueryLessonByCourseIdLogic) QueryLessonByCourseId(courseId string) (resp *types.LearningLessonVO, err error) {
	cid, err := strconv.ParseInt(courseId, 10, 64)
	if err != nil {
		return nil, nil
	}

	userId := authctx.UserID(l.ctx)
	lesson, err := l.svcCtx.LearningLessonModel.FindByUserAndCourseId(l.ctx, userId, cid)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}

	vo := &types.LearningLessonVO{
		Id:              lesson.Id,
		CourseId:        lesson.CourseId,
		Status:          int(lesson.Status),
		LearnedSections: int(lesson.LearnedSections),
	}
	if lesson.WeekFreq.Valid {
		vo.WeekFreq = int(lesson.WeekFreq.Int64)
	}
	vo.PlanStatus = int(lesson.PlanStatus)
	return vo, nil
}
