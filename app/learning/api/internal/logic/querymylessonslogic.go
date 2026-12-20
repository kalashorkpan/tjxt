// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyLessonsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyLessonsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyLessonsLogic {
	return &QueryMyLessonsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMyLessonsLogic) QueryMyLessons(req *types.PageQuery) (resp *types.LearningLessonPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
