// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
)

type IsLessonValidLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewIsLessonValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsLessonValidLogic {
	return &IsLessonValidLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// IsLessonValid 校验当前课程是否已报名，对齐 Java LearningLessonServiceImpl.isLessonValid。
// 返回课表 id，未报名返回 0。
func (l *IsLessonValidLogic) IsLessonValid(courseId string) (resp int64, err error) {
	cid, err := strconv.ParseInt(courseId, 10, 64)
	if err != nil {
		return 0, nil
	}

	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return 0, nil
	}

	lesson, err := l.svcCtx.LearningLessonModel.FindByUserAndCourseId(l.ctx, userId, cid)
	if err != nil {
		if err == model.ErrNotFound {
			return 0, nil
		}
		return 0, err
	}
	return lesson.Id, nil
}
