package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfoByTeacherIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewInfoByTeacherIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoByTeacherIdsLogic {
	return &InfoByTeacherIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据教师id查询学科与课程数量（对齐 Java CourseInfoController.infoByTeacherIds）。
func (l *InfoByTeacherIdsLogic) InfoByTeacherIds(in *course.InfoByTeacherIdsReq) (*course.InfoByTeacherIdsResp, error) {
	teacherIds := in.GetTeacherIds()
	subjectNums := make(map[int64]int32, len(teacherIds))
	courseNums := make(map[int64]int32, len(teacherIds))
	if len(teacherIds) == 0 {
		return &course.InfoByTeacherIdsResp{SubjectNums: subjectNums, CourseNums: courseNums}, nil
	}

	// 1. 查询教师-课程关系
	relations, err := l.svcCtx.CourseTeacherModel.ListByTeacherIds(l.ctx, teacherIds)
	if err != nil {
		return nil, err
	}

	// 2. 统计每个教师的课程数，并收集课程 id
	teacherCourseIds := make(map[int64][]int64) // teacherId -> []courseId
	for _, r := range relations {
		courseNums[r.TeacherId]++
		teacherCourseIds[r.TeacherId] = append(teacherCourseIds[r.TeacherId], r.CourseId)
	}

	// 3. 查询课程-题目关系，统计每个教师的题目数（去重）
	allCourseIds := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, ids := range teacherCourseIds {
		for _, id := range ids {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				allCourseIds = append(allCourseIds, id)
			}
		}
	}
	if len(allCourseIds) > 0 {
		subjectRelations, err := l.svcCtx.CourseSubjectModel.ListByCourseIds(l.ctx, allCourseIds)
		if err != nil {
			return nil, err
		}
		// courseId -> 去重后的 subjectId 集合
		courseSubjectSet := make(map[int64]map[int64]struct{})
		for _, sr := range subjectRelations {
			if _, ok := courseSubjectSet[sr.CourseId]; !ok {
				courseSubjectSet[sr.CourseId] = make(map[int64]struct{})
			}
			courseSubjectSet[sr.CourseId][sr.SubjectId] = struct{}{}
		}
		// 汇总到教师
		for teacherId, courseIds := range teacherCourseIds {
			subjectSet := make(map[int64]struct{})
			for _, cid := range courseIds {
				if ss, ok := courseSubjectSet[cid]; ok {
					for sid := range ss {
						subjectSet[sid] = struct{}{}
					}
				}
			}
			subjectNums[teacherId] = int32(len(subjectSet))
		}
	}

	return &course.InfoByTeacherIdsResp{SubjectNums: subjectNums, CourseNums: courseNums}, nil
}
