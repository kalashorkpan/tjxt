// Package mqconsumer 消费 RabbitMQ 课表事件，驱动报名/退课逻辑（对齐 Java LessonChangeListener）。
package mqconsumer

import (
	"context"
	"encoding/json"

	logic "tianji/app/learning/rpc/internal/logic/learningservice"
	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"
	"tianji/pkg/mqx"

	"github.com/zeromicro/go-zero/core/logx"
)

type lessonEnrollEvent struct {
	UserId    int64   `json:"userId"`
	CourseIds []int64 `json:"courseIds"`
}

type lessonDeleteEvent struct {
	UserId   int64 `json:"userId"`
	CourseId int64 `json:"courseId"`
}

// Start 启动消费者（阻塞，建议在 goroutine 中调用）。MQ 未配置时直接返回。
func Start(svcCtx *svc.ServiceContext) error {
	if svcCtx.Config.RabbitMQ.URL == "" {
		logx.Info("learning mq consumer: RabbitMQ 未配置，跳过")
		return nil
	}
	return mqx.Consume(svcCtx.Config.RabbitMQ.URL, func(ctx context.Context, routingKey string, body []byte) error {
		switch routingKey {
		case mqx.RoutingLessonEnroll:
			var ev lessonEnrollEvent
			if err := json.Unmarshal(body, &ev); err != nil {
				return err
			}
			logic := logic.NewAddUserLessonsLogic(ctx, svcCtx)
			_, err := logic.AddUserLessons(&learning.AddUserLessonsReq{UserId: ev.UserId, CourseIds: ev.CourseIds})
			return err
		case mqx.RoutingLessonDelete:
			var ev lessonDeleteEvent
			if err := json.Unmarshal(body, &ev); err != nil {
				return err
			}
			logic := logic.NewDeleteCourseFromLessonLogic(ctx, svcCtx)
			_, err := logic.DeleteCourseFromLesson(&learning.DeleteCourseFromLessonReq{UserId: ev.UserId, CourseId: ev.CourseId})
			return err
		default:
			logx.WithContext(ctx).Infof("learning mq consumer: 忽略未知路由键 %s", routingKey)
			return nil
		}
	})
}
