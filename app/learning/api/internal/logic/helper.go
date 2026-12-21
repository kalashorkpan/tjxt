package logic

import (
	"context"

	"tianji/app/course/rpc/client/courseservice"
)

// queryCourseSimpleMap 批量查询课程简单信息，返回 courseId → CourseSimpleInfo 映射。
// 对齐 Java LearningLessonServiceImpl.queryCourseSimpleInfoList。
func queryCourseSimpleMap(ctx context.Context, courseRpc courseservice.CourseService, courseIds []int64) (map[int64]*courseservice.CourseSimpleInfo, error) {
	result := make(map[int64]*courseservice.CourseSimpleInfo, len(courseIds))
	if len(courseIds) == 0 {
		return result, nil
	}

	resp, err := courseRpc.GetSimpleInfoList(ctx, &courseservice.GetSimpleInfoListReq{Ids: courseIds})
	if err != nil {
		return result, err
	}
	for _, info := range resp.GetList() {
		result[info.GetId()] = info
	}
	return result, nil
}
