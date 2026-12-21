// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
)

type CountLearningLessonByCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCountLearningLessonByCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountLearningLessonByCourseLogic {
	return &CountLearningLessonByCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CountLearningLessonByCourse 统计课程学习人数，对齐 Java LearningLessonServiceImpl.countLearningLessonByCourse。
func (l *CountLearningLessonByCourseLogic) CountLearningLessonByCourse(courseId string) (resp int, err error) {
	cid, err := strconv.ParseInt(courseId, 10, 64)
	if err != nil {
		return 0, nil
	}
	total, err := l.svcCtx.LearningLessonModel.CountByCourseId(l.ctx, cid)
	if err != nil {
		return 0, err
	}
	return int(total), nil
}
