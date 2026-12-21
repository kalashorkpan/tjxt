// Package dtmx 封装 DTM 分布式事务（SAGA/MSG）的公共配置与辅助方法。
// 对齐 Java 端 Seata 的分布式事务职责，Go 端改用 DTM（轻量、HTTP 分支、无侵入 SDK）。
package dtmx

import (
	"strconv"

	"tianji/pkg/snowflake"
)

// Conf DTM 客户端配置。
// Server: DTM 服务地址，如 http://127.0.0.1:36789/api/dtmsvr
// CallbackBaseUrl: 本服务对外可达的 HTTP 基址，用于拼接 DTM 回调分支 URL
//   （如 http://127.0.0.1:8088），需与网关/内网实际可达地址一致。
type Conf struct {
	Server          string
	CallbackBaseUrl string
}

// NewGid 生成全局事务 id（复用雪花算法，保证跨服务唯一）。
func NewGid() string {
	return strconv.FormatInt(snowflake.Next(), 10)
}

// BranchURL 拼接 DTM 分支回调完整 URL。
func BranchURL(base, path string) string {
	if len(base) == 0 {
		return path
	}
	for len(base) > 0 && base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}
	return base + path
}
