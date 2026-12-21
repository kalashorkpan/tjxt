package learningservicelogic

import (
	"context"

	"tianji/app/learning/model"
	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryLearningRecordByCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryLearningRecordByCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLearningRecordByCourseLogic {
	return &QueryLearningRecordByCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程学习记录（对齐 Java LearningRecordServiceImpl.queryLearningRecordByCourse）。
// 返回课程对应的课表信息（lessonId/courseId/status）。
func (l *QueryLearningRecordByCourseLogic) QueryLearningRecordByCourse(in *learning.QueryLearningRecordByCourseReq) (*learning.QueryLearningRecordByCourseResp, error) {
	lesson, err := l.svcCtx.LearningLessonModel.FindByCourseId(l.ctx, in.GetCourseId())
	if err != nil {
		if err == model.ErrNotFound {
			return &learning.QueryLearningRecordByCourseResp{}, nil
		}
		return nil, err
	}
	return &learning.QueryLearningRecordByCourseResp{
		LessonId: lesson.Id,
		CourseId: lesson.CourseId,
		Status:   int32(lesson.Status),
	}, nil
}
