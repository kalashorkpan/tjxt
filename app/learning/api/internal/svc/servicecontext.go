// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/course/rpc/client/courseservice"
	"tianji/app/learning/api/internal/config"
	"tianji/app/learning/model"
	"tianji/pkg/snowflake"
)

type ServiceContext struct {
	Config config.Config
	// 学习域 model
	LearningLessonModel       model.LearningLessonModel
	LearningRecordModel       model.LearningRecordModel
	InteractionQuestionModel  model.InteractionQuestionModel
	InteractionReplyModel     model.InteractionReplyModel
	NoteModel                 model.NoteModel
	NoteUserModel             model.NoteUserModel
	PointsBoardModel          model.PointsBoardModel
	PointsBoardSeasonModel    model.PointsBoardSeasonModel
	PointsRecordModel         model.PointsRecordModel
	// CourseRpc course 服务 RPC 客户端（查课程信息）
	CourseRpc courseservice.CourseService
}

func NewServiceContext(c config.Config) *ServiceContext {
	if err := snowflake.Init(c.Snowflake.Node); err != nil {
		panic("snowflake init failed: " + err.Error())
	}

	conn := sqlx.NewMysql(c.Mysql.DataSource)

	return &ServiceContext{
		Config:                   c,
		LearningLessonModel:      model.NewLearningLessonModel(conn, c.Cache),
		LearningRecordModel:      model.NewLearningRecordModel(conn, c.Cache),
		InteractionQuestionModel: model.NewInteractionQuestionModel(conn, c.Cache),
		InteractionReplyModel:    model.NewInteractionReplyModel(conn, c.Cache),
		NoteModel:                model.NewNoteModel(conn, c.Cache),
		NoteUserModel:            model.NewNoteUserModel(conn, c.Cache),
		PointsBoardModel:         model.NewPointsBoardModel(conn, c.Cache),
		PointsBoardSeasonModel:   model.NewPointsBoardSeasonModel(conn, c.Cache),
		PointsRecordModel:        model.NewPointsRecordModel(conn, c.Cache),
		CourseRpc:                courseservice.NewCourseService(zrpc.MustNewClient(c.CourseRpc)),
	}
}
