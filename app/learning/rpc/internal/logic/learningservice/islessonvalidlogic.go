package learningservicelogic

import (
	"context"

	"tianji/app/learning/model"
	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsLessonValidLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIsLessonValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsLessonValidLogic {
	return &IsLessonValidLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 校验课程是否有效（对齐 Java LearningLessonServiceImpl.isLessonValid）。
// valid 返回课表 id，未报名或已失效返回 0。
func (l *IsLessonValidLogic) IsLessonValid(in *learning.IsLessonValidReq) (*learning.IsLessonValidResp, error) {
	lesson, err := l.svcCtx.LearningLessonModel.FindByCourseId(l.ctx, in.GetCourseId())
	if err != nil {
		if err == model.ErrNotFound {
			return &learning.IsLessonValidResp{Valid: 0}, nil
		}
		return nil, err
	}
	// 已失效（status=3）视为无效
	if lesson.Status == 3 {
		return &learning.IsLessonValidResp{Valid: 0}, nil
	}
	return &learning.IsLessonValidResp{Valid: lesson.Id}, nil
}
