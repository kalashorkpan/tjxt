package response

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/pkg/errcode"
	"tianji/pkg/requestid"
)

// Resp 对齐 Java 端 R<T>：{code, msg, data, requestId}
type Resp struct {
	Code      int         `json:"code"`
	Msg       string      `json:"msg"`
	Data      interface{} `json:"data,omitempty"`
	RequestId string      `json:"requestId"`
}

// Ok 成功响应，code=200
func Ok(w http.ResponseWriter, r *http.Request, data interface{}) {
	httpx.WriteJson(w, http.StatusOK, &Resp{
		Code:      int(errcode.Success),
		Msg:       "OK",
		Data:      data,
		RequestId: requestid.FromRequest(r),
	})
}

// OkCtx 成功响应（带 context，用于从 ctx 取 requestId）
func OkCtx(ctx context.Context, w http.ResponseWriter, data interface{}) {
	httpx.WriteJson(w, http.StatusOK, &Resp{
		Code:      int(errcode.Success),
		Msg:       "OK",
		Data:      data,
		RequestId: requestid.FromCtx(ctx),
	})
}

// Fail 失败响应，code=0（或业务自定义）
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	code, msg := int(errcode.Failed), err.Error()
	if e, ok := err.(*errcode.BizError); ok {
		code, msg = int(e.Code), e.Msg
	}
	httpx.WriteJson(w, http.StatusOK, &Resp{
		Code:      code,
		Msg:       msg,
		RequestId: requestid.FromRequest(r),
	})
}
