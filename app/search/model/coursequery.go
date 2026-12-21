package model

// CourseQuery 课程搜索查询结果行（对齐 Java search 域 Course PO）。
// 字段映射：
//   - categoryIdLv1/2/3 → course.first_cate_id/second_cate_id/third_cate_id
//   - free              → course.free（0付费，1免费）
//   - type              → course.course_type
//   - price             → course.price（分）
//   - score             → course.score
//   - teacher           → course_teacher.teacher_id（首个展示讲师）
//   - sections          → course.section_num
//   - coverUrl          → course.cover_url
//   - duration          → course.media_duration（秒）
//   - publishTime       → course.publish_time
type CourseRow struct {
	Id            int64  `db:"id"`
	Name          string `db:"name"`
	CategoryIdLv1 int64  `db:"category_id_lv1"`
	CategoryIdLv2 int64  `db:"category_id_lv2"`
	CategoryIdLv3 int64  `db:"category_id_lv3"`
	Free          int64  `db:"free"`
	Type          int64  `db:"type"`
	Price         int64  `db:"price"`
	Score         int64  `db:"score"`
	Teacher       int64  `db:"teacher"`
	Sections      int64  `db:"sections"`
	CoverUrl      string `db:"cover_url"`
	Duration      int64  `db:"duration"`
	PublishTime   string `db:"publish_time"`
}

// SoldRow 课程销量（报名人数）统计行。
type SoldRow struct {
	CourseId int64 `db:"course_id"`
	Sold     int64 `db:"sold"`
}
