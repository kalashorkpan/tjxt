// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"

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

// QueryLearningRecordByCourse 查询指定课程的学习记录，对齐 Java LearningRecordServiceImpl.queryLearningRecordByCourse。
func (l *QueryLearningRecordByCourseLogic) QueryLearningRecordByCourse(courseId string) (resp *types.LearningLessonDTO, err error) {
	cid, err := strconv.ParseInt(courseId, 10, 64)
	if err != nil {
		return nil, nil
	}

	userId := authctx.UserID(l.ctx)

	// 1. 查询课表
	lesson, err := l.svcCtx.LearningLessonModel.FindByUserAndCourseId(l.ctx, userId, cid)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}

	// 2. 查询学习记录
	records, err := l.svcCtx.LearningRecordModel.ListByLessonId(l.ctx, lesson.Id)
	if err != nil {
		return nil, err
	}

	// 3. 组装
	dto := &types.LearningLessonDTO{
		Id:      lesson.Id,
		Records: make([]types.LearningRecordDTO, 0, len(records)),
	}
	if lesson.LatestSectionId.Valid {
		dto.LatestSectionId = lesson.LatestSectionId.Int64
	}
	for _, r := range records {
		recordDTO := types.LearningRecordDTO{
			SectionId: r.SectionId,
			Finished:  r.Finished == 1,
		}
		if r.Moment.Valid {
			recordDTO.Moment = int(r.Moment.Int64)
		}
		dto.Records = append(dto.Records, recordDTO)
	}
	return dto, nil
}
