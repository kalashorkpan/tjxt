-- 联调测试数据（最小集）
-- 1. 课程分类
INSERT INTO tj_course.category (id, name, parent_id, level, priority, status, creater, updater)
VALUES (1001, 'Java 开发', 0, 1, 1, 1, 0, 0)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 2. 已上架付费课程（价格 10000 分 = 100 元，有效期 12 月）
INSERT INTO tj_course.course (
  id, name, course_type, cover_url, first_cate_id, second_cate_id, third_cate_id,
  free, price, template_type, template_url, status, purchase_start_time, purchase_end_time,
  step, score, media_duration, valid_duration, section_num, dep_id, publish_times, publish_time,
  creater, updater
) VALUES (
  1001, 'Java 从入门到精通', 2, 'http://img.example.com/java.jpg', 1001, 0, 0,
  0, 10000, 1, '', 2, '2025-01-01 00:00:00', '2027-12-31 23:59:59',
  7, 45, NULL, 12, 100, 1, 1, '2025-01-01 00:00:00',
  0, 0
)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 第二门课程（用于多课程购物车/优惠分摊测试）
INSERT INTO tj_course.course (
  id, name, course_type, cover_url, first_cate_id, second_cate_id, third_cate_id,
  free, price, template_type, template_url, status, purchase_start_time, purchase_end_time,
  step, score, media_duration, valid_duration, section_num, dep_id, publish_times, publish_time,
  creater, updater
) VALUES (
  1002, 'Go 微服务实战', 2, 'http://img.example.com/go.jpg', 1001, 0, 0,
  0, 20000, 1, '', 2, '2025-01-01 00:00:00', '2027-12-31 23:59:59',
  7, 48, NULL, 6, 80, 1, 1, '2025-01-01 00:00:00',
  0, 0
)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 3. 优惠券模板：满减券，满 10000 减 2000（每满减 discount_type=1）
INSERT INTO tj_promotion.coupon (
  id, name, type, discount_type, `specific`, discount_value, threshold_amount,
  max_discount_amount, obtain_way, issue_begin_time, issue_end_time,
  term_days, term_begin_time, term_end_time, status, total_num, issue_num, used_num,
  user_limit, ext_param, creater, updater
) VALUES (
  2001, '满100减20券', 1, 1, 0, 2000, 10000,
  0, 1, '2025-01-01 00:00:00', '2027-12-31 23:59:59',
  30, NULL, NULL, 1, 1000, 0, 0,
  1, '', 0, 0
)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 4. 用户券（已领取，未使用 status=1）
INSERT INTO tj_promotion.user_coupon (
  id, user_id, coupon_id, term_begin_time, term_end_time, used_time, status
) VALUES (
  3001, 2134994612605947904, 2001, '2026-12-01 00:00:00', '2027-12-31 23:59:59', NULL, 1
)
ON DUPLICATE KEY UPDATE status = VALUES(status);
