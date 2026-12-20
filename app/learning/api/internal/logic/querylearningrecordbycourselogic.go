// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryLearningRecordByCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryLearningRecordByCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLearningRecordByCourseLogic {
	return &QueryLearningRecordByCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryLearningRecordByCourseLogic) QueryLearningRecordByCourse() (resp *types.LearningLessonVO, err error) {
	// todo: add your logic here and delete this line

	return
}
