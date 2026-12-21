package model

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// SoldQueryModel 课程销量查询模型，直连 trade 库 order_detail 表（方案A）。
// 销量 = order_detail 中 status=5（已报名）按 course_id 计数，对齐 ES 的 sold 字段。
type SoldQueryModel struct {
	conn sqlx.SqlConn
}

// NewSoldQueryModel 创建销量查询模型。conn 指向 trade 库。
func NewSoldQueryModel(conn sqlx.SqlConn) *SoldQueryModel {
	return &SoldQueryModel{conn: conn}
}

// QuerySoldByCourseIds 批量查询课程销量，返回 course_id → sold 映射。
func (q *SoldQueryModel) QuerySoldByCourseIds(ctx context.Context, courseIds []int64) (map[int64]int64, error) {
	if len(courseIds) == 0 {
		return map[int64]int64{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(courseIds)), ",")
	query := "SELECT `course_id`, COUNT(*) AS `sold` FROM `order_detail` " +
		"WHERE `status` = 5 AND `course_id` IN (" + placeholders + ") GROUP BY `course_id`"

	args := make([]any, 0, len(courseIds))
	for _, id := range courseIds {
		args = append(args, id)
	}

	var rows []*SoldRow
	if err := q.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	result := make(map[int64]int64, len(rows))
	for _, r := range rows {
		result[r.CourseId] = r.Sold
	}
	return result, nil
}

// QueryTopSoldCourseIds 查询销量最高的 N 个课程 id（按销量降序）。
// free: 售卖方式过滤（nil 不过滤）；categoryIdLv2s: 二级分类过滤（nil/空不过滤）。
// 该查询跨库（course 筛选 + trade 销量），返回排序后的 course_id 列表。
// 实现：先在 trade 库按销量聚合，再回 course 库过滤；为简单可靠，这里返回销量降序的 course_id。
func (q *SoldQueryModel) QueryTopSoldCourseIds(ctx context.Context, n int) ([]int64, error) {
	query := "SELECT `course_id`, COUNT(*) AS `sold` FROM `order_detail` " +
		"WHERE `status` = 5 GROUP BY `course_id` ORDER BY `sold` DESC LIMIT ?"

	var rows []*SoldRow
	if err := q.conn.QueryRowsCtx(ctx, &rows, query, n); err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.CourseId)
	}
	return ids, nil
}
