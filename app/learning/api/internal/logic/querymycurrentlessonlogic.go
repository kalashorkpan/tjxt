// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/rpc/client/courseservice"
	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyCurrentLessonLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyCurrentLessonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyCurrentLessonLogic {
	return &QueryMyCurrentLessonLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyCurrentLesson 查询我正在学习的课程，对齐 Java LearningLessonServiceImpl.queryMyCurrentLesson。
func (l *QueryMyCurrentLessonLogic) QueryMyCurrentLesson() (resp *types.LearningLessonVO, err error) {
	userId := authctx.UserID(l.ctx)

	lesson, err := l.svcCtx.LearningLessonModel.FindMyCurrentLesson(l.ctx, userId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}

	// 查询课程信息
	cInfo, err := l.svcCtx.CourseRpc.GetCourseInfoById(l.ctx, &courseservice.GetCourseInfoByIdReq{Id: lesson.CourseId})
	if err != nil {
		return nil, err
	}

	// 统计课表课程数
	courseAmount, err := l.svcCtx.LearningLessonModel.CountByUserId(l.ctx, userId)
	if err != nil {
		return nil, err
	}

	vo := &types.LearningLessonVO{
		Id:              lesson.Id,
		CourseId:        lesson.CourseId,
		CourseName:      cInfo.GetName(),
		CourseCoverUrl:  cInfo.GetCoverUrl(),
		Sections:        int(cInfo.GetSectionNum()),
		Status:          int(lesson.Status),
		LearnedSections: int(lesson.LearnedSections),
		CourseAmount:    int(courseAmount),
	}
	if lesson.WeekFreq.Valid {
		vo.WeekFreq = int(lesson.WeekFreq.Int64)
	}

	// 查询最近学习的小节信息
	if lesson.LatestSectionId.Valid && lesson.LatestSectionId.Int64 > 0 {
		cataResp, err := l.svcCtx.CourseRpc.BatchQueryCatalogue(l.ctx,
			&courseservice.BatchQueryCatalogueReq{Ids: []int64{lesson.LatestSectionId.Int64}})
		if err == nil && len(cataResp.GetList()) > 0 {
			cata := cataResp.GetList()[0]
			vo.LatestSectionName = cata.GetName()
			vo.LatestSectionIndex = int(cata.GetCIndex())
		}
	}

	return vo, nil
}
