package errcode

import "net/http"

// 统一错误码：前三位遵循 HTTP 状态码，后三位为业务细分
type ErrCode struct {
	Code int
	Msg  string
}

func (e *ErrCode) Error() string { return e.Msg }

var (
	OK           = &ErrCode{0, "ok"}
	ParamInvalid = &ErrCode{400001, "参数错误"}
	Unauthorized = &ErrCode{401001, "未登录"}
	Forbidden    = &ErrCode{403001, "无权限"}
	NotFound     = &ErrCode{404001, "资源不存在"}
	Internal     = &ErrCode{500001, "服务内部错误"}
	DbError      = &ErrCode{500002, "数据库错误"}
)

// HTTPStatus 将业务码映射回 HTTP 状态码
func HTTPStatus(code int) int {
	if code == 0 {
		return http.StatusOK
	}
	return code / 1000
}
