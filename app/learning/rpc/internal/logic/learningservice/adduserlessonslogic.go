package learningservicelogic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/course/rpc/client/courseservice"
	"tianji/app/learning/model"
	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddUserLessonsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddUserLessonsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddUserLessonsLogic {
	return &AddUserLessonsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// AddUserLessons 报名成功生成学习课表，对齐 Java LearningLessonServiceImpl.addUserLessons。
// 由 trade 服务在支付成功后回调（替代 Java 的 MQ 通知 LessonChangeListener.listenLessonPay）。
func (l *AddUserLessonsLogic) AddUserLessons(in *learning.AddUserLessonsReq) (*learning.AddUserLessonsResp, error) {
	userId := in.GetUserId()
	courseIds := in.GetCourseIds()
	if userId <= 0 || len(courseIds) == 0 {
		l.Logger.Errorf("报名通知参数有误，userId=%d courseIds=%v", userId, courseIds)
		return &learning.AddUserLessonsResp{Success: false}, nil
	}

	// 1.查询课程信息（含学习有效期 validDuration，单位月）
	cInfoList, err := l.svcCtx.CourseRpc.GetSimpleInfoList(l.ctx, &courseservice.GetSimpleInfoListReq{Ids: courseIds})
	if err != nil {
		return nil, err
	}
	if cInfoList == nil || len(cInfoList.List) == 0 {
		l.Logger.Errorf("课程信息不存在，无法添加到课表，courseIds=%v", courseIds)
		return &learning.AddUserLessonsResp{Success: false}, nil
	}

	// 2.遍历构造 LearningLesson（已存在则幂等跳过）
	now := time.Now()
	lessons := make([]*model.LearningLesson, 0, len(cInfoList.List))
	for _, cInfo := range cInfoList.List {
		// 幂等：该用户已报名该课程则跳过，避免重复插入
		exist, err := l.svcCtx.LearningLessonModel.FindByUserAndCourseId(l.ctx, userId, cInfo.Id)
		if err != nil && err != model.ErrNotFound {
			return nil, err
		}
		if exist != nil {
			l.Logger.Infof("用户 %d 课程 %d 已在课表中，跳过", userId, cInfo.Id)
			continue
		}

		lesson := &model.LearningLesson{
			Id:         snowflake.Next(),
			UserId:     userId,
			CourseId:   cInfo.Id,
			Status:     0, // 0-未学习
			PlanStatus: 0, // 0-没有计划
		}
		// 有效期：validDuration > 0 时，过期时间 = now + validDuration 个月
		if cInfo.ValidDuration > 0 {
			expireTime := now.AddDate(0, int(cInfo.ValidDuration), 0)
			lesson.ExpireTime = sql.NullTime{Time: expireTime, Valid: true}
		}
		lessons = append(lessons, lesson)
	}

	// 3.批量新增
	if len(lessons) > 0 {
		if err := l.svcCtx.LearningLessonModel.InsertBatch(l.ctx, lessons); err != nil {
			return nil, err
		}
	}

	return &learning.AddUserLessonsResp{Success: true}, nil
}
