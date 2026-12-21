package logic

import (
	"database/sql"
	"time"

	"tianji/pkg/errcode"
)

// 积分类型（对齐 Java PointsType）
const (
	PointsTypeLearn   = 1 // 课程学习
	PointsTypeSign    = 2 // 每日签到
	PointsTypeQA      = 3 // 课程问答
	PointsTypeNote    = 4 // 课程笔记
	PointsTypeComment = 5 // 课程评价
)

// 积分奖励值（对齐 Java 业务约定，此处为简化约定）
const (
	PointsSignReward = 10 // 签到奖励积分
)

// nowTime 返回当前时间。
func nowTime() time.Time {
	return time.Now()
}

// sqlNullInt64 将 int64 转为 sql.NullInt64。
func sqlNullInt64(v int64) sql.NullInt64 {
	return sql.NullInt64{Int64: v, Valid: true}
}

// boolToInt64 将 bool 转为 int64（true=1, false=0）。
func boolToInt64(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// notFoundErr 返回统一的「记录不存在」错误。
func notFoundErr() error {
	return errcode.New("记录不存在")
}

// pages 计算总页数。
func pages(total, pageSize int64) int64 {
	if pageSize <= 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}
