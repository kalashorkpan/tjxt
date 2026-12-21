package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

// pathInt64 从路径参数解析 int64，解析失败返回 0。
func pathInt64(r *http.Request, key string) int64 {
	v, _ := strconv.ParseInt(pathvar.Vars(r)[key], 10, 64)
	return v
}

// parseIdList 从请求体解析 id 列表（JSON 数组），兼容 {"ids":[...]} 形式。
func parseIdList(r *http.Request) []int64 {
	if r.Body == nil {
		return nil
	}
	var ids []int64
	decoder := json.NewDecoder(r.Body)
	// 优先按数组解析
	if err := decoder.Decode(&ids); err == nil {
		return ids
	}
	return nil
}
