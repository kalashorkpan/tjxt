package response

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/pkg/errcode"
)

// Resp 统一响应结构
type Resp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Ok 成功响应
func Ok(w http.ResponseWriter, data interface{}) {
	httpx.WriteJson(w, http.StatusOK, &Resp{Code: 0, Msg: "ok", Data: data})
}

// Fail 失败响应
func Fail(w http.ResponseWriter, err error) {
	code, msg := errcode.Internal.Code, errcode.Internal.Msg
	if e, ok := err.(*errcode.ErrCode); ok {
		code, msg = e.Code, e.Msg
	}
	httpx.WriteJson(w, errcode.HTTPStatus(code), &Resp{Code: code, Msg: msg})
}
