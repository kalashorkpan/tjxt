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

// 统计课程学习人数（对齐 Java LearningLessonServiceImpl.countLearningLessonByCourse）。
func (l *CountLearningLessonByCourseLogic) CountLearningLessonByCourse(in *learning.CountLearningLessonByCourseReq) (*learning.CountLearningLessonByCourseResp, error) {
	total, err := l.svcCtx.LearningLessonModel.CountByCourseId(l.ctx, in.GetCourseId())
	if err != nil {
		return nil, err
	}
	return &learning.CountLearningLessonByCourseResp{Count: int32(total)}, nil
}
