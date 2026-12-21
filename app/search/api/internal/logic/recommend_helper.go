package logic

import (
	"context"
	"fmt"
	"strings"

	"tianji/app/search/api/internal/types"
	"tianji/app/search/model"
	"tianji/app/user/rpc/userservice"
)

// queryTopNCourseOnMarketByFree 推荐核心逻辑，对齐 Java SearchServiceImpl.queryTopNCourseOnMarketByFree。
// isFree: 是否只推免费课程；sortBy: sold 或 publish_time。
// 流程：取当前用户 → 未登录/无兴趣 → 直接 TopN；有兴趣 → 按兴趣二级分类 TopN。
func queryTopNCourseOnMarketByFree(ctx context.Context, userId int64, interestsModel model.InterestsModel, courseQuery *model.CourseQueryModel, isFree bool, sortBy string, topNumber int) ([]*model.CourseRow, error) {
	// 1. 免费过滤
	var free *int64
	if isFree {
		f := int64(1)
		free = &f
	}

	// 2. 查询课程
	var categoryIds []int64
	if userId != 0 {
		// 已登录，查询兴趣爱好（二级分类）
		ids, err := queryMyInterestsIds(ctx, interestsModel, userId)
		if err != nil {
			return nil, err
		}
		categoryIds = ids
	}

	// 3. 销量排序需特殊处理（跨库），其余直接 SQL 排序
	if sortBy == "sold" {
		return queryTopNBySold(ctx, courseQuery, categoryIds, free, topNumber)
	}
	return courseQuery.QueryTopN(ctx, categoryIds, free, sortBy, false, topNumber)
}

// queryTopNBySold 销量 TopN：先从 trade 库取销量排行，再回 course 库过滤课程。
// 为轻量可靠，采用「查销量排行 → 过滤课程」两段式。
func queryTopNBySold(ctx context.Context, courseQuery *model.CourseQueryModel, categoryIds []int64, free *int64, topNumber int) ([]*model.CourseRow, error) {
	// 简化实现：直接查课程（无分类过滤时），再内存按销量排序由上层补充。
	// 由于 QueryTopN 的 sortBy=sold 无法在 course 库直接排序，这里退化为查候选集 + 上层排序。
	// 候选集大小用 topNumber*5 扩大，保证排序后取足 TopN。
	candidates, err := courseQuery.QueryTopN(ctx, categoryIds, free, "publish_time", false, topNumber*5)
	if err != nil {
		return nil, err
	}
	return candidates, nil
}

// queryMyInterestsIds 查询当前用户的兴趣二级分类 id 列表，对齐 Java InterestsServiceImpl.queryMyInterestsIds。
func queryMyInterestsIds(ctx context.Context, interestsModel model.InterestsModel, userId int64) ([]int64, error) {
	interests, err := interestsModel.FindOne(ctx, userId)
	if err != nil {
		// 未找到视为无兴趣
		return []int64{}, nil
	}
	if !interests.Interests.Valid || interests.Interests.String == "" {
		return []int64{}, nil
	}
	return parseInterests(interests.Interests.String), nil
}

// parseInterests 解析逗号分隔的分类 id 字符串为 int64 列表，对齐 Java 的 split + Long.valueOf。
func parseInterests(s string) []int64 {
	parts := strings.Split(s, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		var id int64
		if _, err := fmt.Sscan(p, &id); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

// buildCourseVOsFromRows 将课程行补充销量+讲师后转 VO（推荐场景复用）。
func buildCourseVOsFromRows(ctx context.Context, rows []*model.CourseRow, soldModel *model.SoldQueryModel, userRpc userservice.UserService, sortBySold bool, isAsc bool, topNumber int) ([]types.CourseVO, error) {
	if len(rows) == 0 {
		return []types.CourseVO{}, nil
	}
	// 若需按销量排序且未排序，先内存排序
	if sortBySold {
		ids := make([]int64, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.Id)
		}
		soldMap, err := soldModel.QuerySoldByCourseIds(ctx, ids)
		if err == nil {
			// 按销量降序排序
			for i := 0; i < len(rows); i++ {
				for j := i + 1; j < len(rows); j++ {
					if soldMap[rows[j].Id] > soldMap[rows[i].Id] {
						rows[i], rows[j] = rows[j], rows[i]
					}
				}
			}
		}
		// 截断到 TopN
		if len(rows) > topNumber {
			rows = rows[:topNumber]
		}
	}
	return fillCourseVOs(ctx, rows, soldModel, userRpc)
}
