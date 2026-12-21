// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfoByTeacherIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfoByTeacherIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoByTeacherIdsLogic {
	return &InfoByTeacherIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InfoByTeacherIdsLogic) InfoByTeacherIds(teacherIds []int64) (resp []types.SubNumAndCourseNumDTO, err error) {
	// 查询讲师-课程关系，按讲师统计课程数
	rels, err := l.svcCtx.CourseTeacherModel.ListByTeacherIds(l.ctx, teacherIds)
	if err != nil {
		return nil, err
	}
	courseCount := make(map[int64]int, len(teacherIds))
	for _, r := range rels {
		courseCount[r.TeacherId]++
	}
	resp = make([]types.SubNumAndCourseNumDTO, 0, len(teacherIds))
	for _, tid := range teacherIds {
		resp = append(resp, types.SubNumAndCourseNumDTO{
			TeacherId: tid,
			CourseNum: courseCount[tid],
			SubjectNum: 0, // 题目数需跨 exam 服务统计，此处简化
		})
	}
	return resp, nil
}
