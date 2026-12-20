package learningservicelogic

import (
	"context"

	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountLearningLessonByCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCountLearningLessonByCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountLearningLessonByCourseLogic {
	return &CountLearningLessonByCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 统计课程学习人数
func (l *CountLearningLessonByCourseLogic) CountLearningLessonByCourse(in *learning.CountLearningLessonByCourseReq) (*learning.CountLearningLessonByCourseResp, error) {
	// todo: add your logic here and delete this line

	return &learning.CountLearningLessonByCourseResp{}, nil
}
