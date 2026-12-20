package page

// PageQuery 对齐 Java PageQuery：分页请求参数
type PageQuery struct {
	PageNo   int `form:"pageNo,default=1"`
	PageSize int `form:"pageSize,default=10"`
}

// PageDTO 对齐 Java PageDTO<T>：分页响应
type PageDTO[T any] struct {
	Total int64 `json:"total"`
	Pages int64 `json:"pages"`
	List  []T   `json:"list"`
}

// Of 构建分页结果
func Of[T any](total, pageNo, pageSize int64, list []T) *PageDTO[T] {
	pages := int64(0)
	if pageSize > 0 {
		pages = (total + pageSize - 1) / pageSize
	}
	return &PageDTO[T]{Total: total, Pages: pages, List: list}
}

// Offset 计算 SQL offset
func (q PageQuery) Offset() int {
	if q.PageNo < 1 {
		q.PageNo = 1
	}
	return (q.PageNo - 1) * q.PageSize
}
