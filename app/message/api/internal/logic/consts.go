package logic

import (
	"database/sql"
	"time"

	"tianji/pkg/errcode"
)

// 通知类型（对齐 Java NoticeType）
const (
	NoticeTypeSystem = 0 // 系统通知
	NoticeTypeNote   = 1 // 笔记通知
	NoticeTypeQA     = 2 // 问答通知
	NoticeTypeOther  = 3 // 其它通知
	NoticeTypeDM     = 4 // 私信
)

// 公告任务状态（finished 字段）
const (
	NoticeTaskUnfinished = 0 // 未完成
	NoticeTaskFinished   = 1 // 已完成
)

// nowTime 返回当前时间。
func nowTime() time.Time {
	return time.Now()
}

// sqlNullTime 将 time.Time 转为 sql.NullTime。
func sqlNullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}

// sqlNullString 将 string 转为 sql.NullString。
func sqlNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}

// sqlNullInt64 将 int64 转为 sql.NullInt64。
func sqlNullInt64(v int64) sql.NullInt64 {
	return sql.NullInt64{Int64: v, Valid: true}
}

// byteOf 将 bool 转为 byte（1-true, 0-false）。
func byteOf(b bool) byte {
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
