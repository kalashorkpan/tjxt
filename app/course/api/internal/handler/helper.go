package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

// pathInt64 从路径参数解析 int64，失败返回 0。
func pathInt64(r *http.Request, key string) int64 {
	v, _ := strconv.ParseInt(pathvar.Vars(r)[key], 10, 64)
	return v
}

// pathInt 从路径参数解析 int，失败返回 0。
func pathInt(r *http.Request, key string) int {
	v, _ := strconv.Atoi(pathvar.Vars(r)[key])
	return v
}

// queryInt64List 从 query 参数解析 int64 列表（支持逗号分隔或重复参数）。
func queryInt64List(r *http.Request, key string) []int64 {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		if id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
