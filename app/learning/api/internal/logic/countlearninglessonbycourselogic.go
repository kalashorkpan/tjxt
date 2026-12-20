// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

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

func (l *CountLearningLessonByCourseLogic) CountLearningLessonByCourse() (resp int, err error) {
	// todo: add your logic here and delete this line

	return
}
