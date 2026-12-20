// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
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

func (l *DeleteCourseFromLessonLogic) DeleteCourseFromLesson() error {
	// todo: add your logic here and delete this line

	return nil
}
