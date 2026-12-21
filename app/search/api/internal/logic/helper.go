package logic

import (
	"context"

	"tianji/app/search/api/internal/types"
	"tianji/app/search/model"
	"tianji/app/user/rpc/userservice"
)

// fillCourseVOs 将课程查询结果补充销量 + 讲师信息，转换为 CourseVO 列表。
// 对齐 Java SearchServiceImpl.queryTopNByCategoryIdLv2sAndFree 与 queryCoursesForPortal 的 VO 组装逻辑。
func fillCourseVOs(ctx context.Context, rows []*model.CourseRow, soldModel *model.SoldQueryModel, userRpc userservice.UserService) ([]types.CourseVO, error) {
	if len(rows) == 0 {
		return []types.CourseVO{}, nil
	}

	// 1. 提取课程 id 与讲师 id
	courseIds := make([]int64, 0, len(rows))
	teacherIds := make([]int64, 0, len(rows))
	for _, r := range rows {
		courseIds = append(courseIds, r.Id)
		if r.Teacher > 0 {
			teacherIds = append(teacherIds, r.Teacher)
		}
	}

	// 2. 查询销量
	soldMap, err := soldModel.QuerySoldByCourseIds(ctx, courseIds)
	if err != nil {
		soldMap = map[int64]int64{}
	}

	// 3. 查询讲师详情（对齐 Java：teacherIds.remove(0L)，空则跳过）
	teacherMap := map[int64]*userservice.UserDTO{}
	if len(teacherIds) > 0 {
		userResp, err := userRpc.QueryUserByIds(ctx, &userservice.QueryUserByIdsReq{Ids: teacherIds})
		if err == nil {
			for _, u := range userResp.Users {
				teacherMap[u.Id] = u
			}
		}
	}

	// 4. 组装 VO
	vos := make([]types.CourseVO, 0, len(rows))
	for _, r := range rows {
		vo := types.CourseVO{
			Id:       r.Id,
			Name:     r.Name,
			Price:    r.Price,
			Icon:     "",
			Duration: r.Duration,
			CoverUrl: r.CoverUrl,
			Sections: r.Sections,
			Sold:     soldMap[r.Id],
		}
		// 讲师名（无则"匿名"，对齐 Java tMap.getOrDefault(..., "匿名")）
		if t, ok := teacherMap[r.Teacher]; ok {
			vo.Teacher = t.Name
			vo.Icon = t.Icon
		} else {
			vo.Teacher = "匿名"
		}
		vos = append(vos, vo)
	}
	return vos, nil
}
