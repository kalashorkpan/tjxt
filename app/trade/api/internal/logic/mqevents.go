package logic

import (
	"context"
	"encoding/json"
	"errors"

	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/mqx"
)

// LessonDeleteEvent 退课事件（退款成功后发布，learning 消费删除课表）。
type LessonDeleteEvent struct {
	UserId   int64 `json:"userId"`
	CourseId int64 `json:"courseId"`
}

// publishLessonDelete 发布退课事件。MQ 不可用时返回 error，调用方降级 RPC。
func publishLessonDelete(ctx context.Context, svcCtx *svc.ServiceContext, userId, courseId int64) error {
	if svcCtx.MqPublisher == nil {
		return errMqUnavailable
	}
	body, err := json.Marshal(&LessonDeleteEvent{UserId: userId, CourseId: courseId})
	if err != nil {
		return err
	}
	return svcCtx.MqPublisher.Publish(ctx, mqx.RoutingLessonDelete, body)
}

var errMqUnavailable = errors.New("rabbitmq publisher unavailable")
