package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// CourseQueryModel 课程搜索/推荐查询模型，直连 course 库（方案A，替代 ES）。
// 对齐 Java SearchServiceImpl + CourseRepository 的 ES DSL，翻译为 SQL。
type CourseQueryModel struct {
	conn sqlx.SqlConn
}

// NewCourseQueryModel 创建课程查询模型。conn 指向 course 库。
func NewCourseQueryModel(conn sqlx.SqlConn) *CourseQueryModel {
	return &CourseQueryModel{conn: conn}
}

// courseColumns 课程查询所需字段（联表 course + course_teacher）。
// 讲师取该课程第一个展示讲师（c_index 最小），无讲师时 teacher=0。
const courseColumns = "c.`id`, c.`name`, c.`first_cate_id` AS `category_id_lv1`, " +
	"c.`second_cate_id` AS `category_id_lv2`, c.`third_cate_id` AS `category_id_lv3`, " +
	"c.`free`, c.`course_type` AS `type`, c.`price`, c.`score`, " +
	"COALESCE(t.`teacher_id`, 0) AS `teacher`, c.`section_num` AS `sections`, " +
	"c.`cover_url`, COALESCE(c.`media_duration`, 0) AS `duration`, " +
	"IFNULL(c.`publish_time`, '') AS `publish_time`"

// courseJoin teacher 子查询：每个课程取一条展示讲师（按 c_index 升序取第一条）。
// 用聚合子查询避免 c_index 重复导致的多行问题。
const courseJoin = "LEFT JOIN (SELECT ct.`course_id`, ct.`teacher_id` FROM `course_teacher` ct " +
	"INNER JOIN (SELECT `course_id`, MIN(`c_index`) AS `min_index` FROM `course_teacher` " +
	"WHERE `deleted` = 0 AND `is_show` = 1 GROUP BY `course_id`) m " +
	"ON ct.`course_id` = m.`course_id` AND ct.`c_index` = m.`min_index` " +
	"WHERE ct.`deleted` = 0 AND ct.`is_show` = 1) t ON t.`course_id` = c.`id`"

// CourseQueryCond 课程查询条件，对齐 CoursePageQuery 的过滤维度。
type CourseQueryCond struct {
	Keyword       string // 名称模糊匹配（替代 matchPhraseQuery name）
	CategoryIdLv1 int64  // 一级分类，<=0 忽略
	CategoryIdLv2 int64  // 二级分类，<=0 忽略
	CategoryIdLv3 int64  // 三级分类，<=0 忽略
	Free          *int64 // 售卖方式：0付费/1免费，nil 不过滤
	Status        int64  // 课程状态，<=0 忽略
	Type          int64  // 课程类型，<=0 忽略
}

// buildWhere 构建 where 条件，返回 SQL 片段与参数。
func (q *CourseQueryModel) buildWhere(cond CourseQueryCond, extra string, extraArgs []any) (string, []any) {
	var clauses []string
	var args []any

	clauses = append(clauses, "c.`deleted` = 0")

	if cond.Keyword != "" {
		clauses = append(clauses, "c.`name` LIKE ?")
		args = append(args, "%"+cond.Keyword+"%")
	}
	if cond.CategoryIdLv1 > 0 {
		clauses = append(clauses, "c.`first_cate_id` = ?")
		args = append(args, cond.CategoryIdLv1)
	}
	if cond.CategoryIdLv2 > 0 {
		clauses = append(clauses, "c.`second_cate_id` = ?")
		args = append(args, cond.CategoryIdLv2)
	}
	if cond.CategoryIdLv3 > 0 {
		clauses = append(clauses, "c.`third_cate_id` = ?")
		args = append(args, cond.CategoryIdLv3)
	}
	if cond.Free != nil {
		clauses = append(clauses, "c.`free` = ?")
		args = append(args, *cond.Free)
	}
	if cond.Status > 0 {
		clauses = append(clauses, "c.`status` = ?")
		args = append(args, cond.Status)
	}
	if cond.Type > 0 {
		clauses = append(clauses, "c.`course_type` = ?")
		args = append(args, cond.Type)
	}
	if extra != "" {
		clauses = append(clauses, extra)
		args = append(args, extraArgs...)
	}

	return strings.Join(clauses, " AND "), args
}

// CountByCond 统计符合条件的课程总数。
func (q *CourseQueryModel) CountByCond(ctx context.Context, cond CourseQueryCond) (int64, error) {
	where, args := q.buildWhere(cond, "", nil)
	query := "SELECT COUNT(*) FROM `course` c " + courseJoin + " WHERE " + where

	var total int64
	if err := q.conn.QueryRowCtx(ctx, &total, query, args...); err != nil {
		return 0, err
	}
	return total, nil
}

// PageQuery 分页查询课程列表。
// sortBy: 排序字段，为空默认按 publish_time 降序；isAsc 是否升序。
func (q *CourseQueryModel) PageQuery(ctx context.Context, cond CourseQueryCond, sortBy string, isAsc bool, pageNo, pageSize int) ([]*CourseRow, error) {
	where, args := q.buildWhere(cond, "", nil)

	orderBy := "c.`publish_time` DESC"
	if sortBy != "" {
		// 白名单字段，防止 SQL 注入
		col, ok := sortColumnMap[sortBy]
		if !ok {
			col = "c.`publish_time`"
		}
		dir := "DESC"
		if isAsc {
			dir = "ASC"
		}
		orderBy = col + " " + dir
	}

	offset := (pageNo - 1) * pageSize
	query := fmt.Sprintf("SELECT %s FROM `course` c %s WHERE %s ORDER BY %s LIMIT ? OFFSET ?",
		courseColumns, courseJoin, where, orderBy)
	args = append(args, pageSize, offset)

	var rows []*CourseRow
	if err := q.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

// QueryTopN 查询 TopN 课程（推荐场景）。
// categoryIdLv2s: 二级分类过滤（nil/空表示不过滤）；free：售卖方式过滤（nil 不过滤）。
// sortBy: 排序字段（sold 或 publish_time）；isAsc 是否升序；n：数量。
func (q *CourseQueryModel) QueryTopN(ctx context.Context, categoryIdLv2s []int64, free *int64, sortBy string, isAsc bool, n int) ([]*CourseRow, error) {
	cond := CourseQueryCond{}
	cond.Free = free

	var extra string
	var extraArgs []any
	if len(categoryIdLv2s) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(categoryIdLv2s)), ",")
		extra = "c.`second_cate_id` IN (" + placeholders + ")"
		for _, id := range categoryIdLv2s {
			extraArgs = append(extraArgs, id)
		}
	}
	where, args := q.buildWhere(cond, extra, extraArgs)

	col, ok := sortColumnMap[sortBy]
	if !ok {
		col = "c.`publish_time`"
	}
	dir := "DESC"
	if isAsc {
		dir = "ASC"
	}

	query := fmt.Sprintf("SELECT %s FROM `course` c %s WHERE %s ORDER BY %s LIMIT ?",
		courseColumns, courseJoin, where, col+" "+dir)
	args = append(args, n)

	var rows []*CourseRow
	if err := q.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

// QueryIdsByName 按名称模糊匹配查询课程 id（替代 matchPhraseQuery name）。
func (q *CourseQueryModel) QueryIdsByName(ctx context.Context, keyword string) ([]int64, error) {
	query := "SELECT `id` FROM `course` WHERE `deleted` = 0 AND `name` LIKE ? ORDER BY `publish_time` DESC"
	var ids []int64
	if err := q.conn.QueryRowsCtx(ctx, &ids, query, "%"+keyword+"%"); err != nil {
		return nil, err
	}
	return ids, nil
}

// sortColumnMap 排序字段白名单（对齐 CourseRepository 的 ES 字段名 → MySQL 列）。
// 注：sold 销量来自 trade 库 order_detail，无法在此联表，由上层单独处理。
var sortColumnMap = map[string]string{
	"publishTime":  "c.`publish_time`",
	"publish_time": "c.`publish_time`",
	"score":        "c.`score`",
	"price":        "c.`price`",
	"id":           "c.`id`",
	"name":         "c.`name`",
}
