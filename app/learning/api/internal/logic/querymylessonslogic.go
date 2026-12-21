// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyLessonsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyLessonsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyLessonsLogic {
	return &QueryMyLessonsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyLessons 分页查询我的课表，对齐 Java LearningLessonServiceImpl.queryMyLessons。
func (l *QueryMyLessonsLogic) QueryMyLessons(req *types.PageQuery) (resp *types.LearningLessonPageDTO, err error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	userId := authctx.UserID(l.ctx)
	lessons, total, err := l.svcCtx.LearningLessonModel.FindMyLessonsPage(l.ctx, userId, req.PageNo, req.PageSize)
	if err != nil {
		return nil, err
	}

	pages := (total + int64(req.PageSize) - 1) / int64(req.PageSize)
	if total == 0 {
		return &types.LearningLessonPageDTO{Total: 0, Pages: 0, List: []types.LearningLessonVO{}}, nil
	}

	// 查询课程信息
	courseIds := make([]int64, 0, len(lessons))
	for _, ls := range lessons {
		courseIds = append(courseIds, ls.CourseId)
	}
	cMap, err := queryCourseSimpleMap(l.ctx, l.svcCtx.CourseRpc, courseIds)
	if err != nil {
		return nil, err
	}

	list := make([]types.LearningLessonVO, 0, len(lessons))
	for _, ls := range lessons {
		vo := types.LearningLessonVO{
			Id:              ls.Id,
			CourseId:        ls.CourseId,
			Status:          int(ls.Status),
			LearnedSections: int(ls.LearnedSections),
		}
		if ls.WeekFreq.Valid {
			vo.WeekFreq = int(ls.WeekFreq.Int64)
		}
		if c, ok := cMap[ls.CourseId]; ok {
			vo.CourseName = c.GetName()
			vo.CourseCoverUrl = c.GetCoverUrl()
			vo.Sections = int(c.GetSectionNum())
		}
		list = append(list, vo)
	}

	return &types.LearningLessonPageDTO{Total: total, Pages: pages, List: list}, nil
}
