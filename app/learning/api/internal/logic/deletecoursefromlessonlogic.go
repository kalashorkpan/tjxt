// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/authctx"
)

type DeleteCourseFromLessonLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCourseFromLessonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCourseFromLessonLogic {
	return &DeleteCourseFromLessonLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteCourseFromLesson 删除指定课程信息，对齐 Java LearningLessonServiceImpl.deleteCourseFromLesson。
func (l *DeleteCourseFromLessonLogic) DeleteCourseFromLesson(courseId string) error {
	cid, err := strconv.ParseInt(courseId, 10, 64)
	if err != nil {
		return nil
	}

	userId := authctx.UserID(l.ctx)
	return l.svcCtx.LearningLessonModel.DeleteByUserAndCourseId(l.ctx, userId, cid)
}
