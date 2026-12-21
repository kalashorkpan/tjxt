package logic

import "time"

// 媒体状态（对齐 Java MediaStatus）
const (
	MediaStatusUploading = 1 // 上传中
	MediaStatusUploaded  = 2 // 已上传
)

// 文件状态（对齐 Java FileStatus）
const (
	FileStatusPending = 1 // 待上传
	FileStatusUpload  = 2 // 已上传，未使用
	FileStatusUsed    = 3 // 已使用
)

// nowTime 返回当前时间。
func nowTime() time.Time {
	return time.Now()
}
