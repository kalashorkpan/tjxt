package learningservicelogic

import (
	"context"

	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCourseFromLessonLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteCourseFromLessonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCourseFromLessonLogic {
	return &DeleteCourseFromLessonLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DeleteCourseFromLesson 退款成功后删除学习课表，对齐 Java LearningLessonServiceImpl.deleteCourseFromLesson。
// 由 trade 服务在退款成功后回调（替代 Java 的 MQ 通知 LessonChangeListener.listenLessonRefund）。
func (l *DeleteCourseFromLessonLogic) DeleteCourseFromLesson(in *learning.DeleteCourseFromLessonReq) (*learning.DeleteCourseFromLessonResp, error) {
	userId := in.GetUserId()
	courseId := in.GetCourseId()
	if userId <= 0 || courseId <= 0 {
		l.Logger.Errorf("删除课表参数有误，userId=%d courseId=%d", userId, courseId)
		return &learning.DeleteCourseFromLessonResp{Success: false}, nil
	}

	if err := l.svcCtx.LearningLessonModel.DeleteByUserAndCourseId(l.ctx, userId, courseId); err != nil {
		return nil, err
	}

	return &learning.DeleteCourseFromLessonResp{Success: true}, nil
}
