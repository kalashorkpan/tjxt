// Package response 提供全局统一响应初始化。
// 在服务启动时调用 Init()，让所有 go-zero httpx 的成功/失败响应
// 统一为天机学堂约定的 {code, msg, data, requestId} 结构（code=200 成功，code=0 失败）。
package response

import (
	"context"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/pkg/errcode"
	"tianji/pkg/requestid"
)

// Init 设置全局成功/失败响应处理器。需在每个服务的 main 中调用一次。
func Init() {
	// 成功响应统一包装
	httpx.SetOkHandler(func(ctx context.Context, data any) any {
		return &Resp{
			Code:      int(errcode.Success),
			Msg:       "OK",
			Data:      data,
			RequestId: requestid.FromCtx(ctx),
		}
	})

	// 失败响应统一包装
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		code, msg := int(errcode.Failed), err.Error()
		if e, ok := err.(*errcode.BizError); ok {
			code, msg = int(e.Code), e.Msg
		}
		return 200, &Resp{
			Code:      code,
			Msg:       msg,
			RequestId: requestid.FromCtx(ctx),
		}
	})
}
