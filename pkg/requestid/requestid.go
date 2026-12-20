package requestid

import (
	"context"
	"net/http"
)

const (
	HeaderKey = "requestId"
	ctxKey    = "tj-request-id"
)

// FromRequest 从请求头取 requestId，用于链路追踪（网关→服务→RPC）
func FromRequest(r *http.Request) string {
	return r.Header.Get(HeaderKey)
}

// WithCtx 将 requestId 注入 context
func WithCtx(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey, id)
}

// FromCtx 从 context 取 requestId
func FromCtx(ctx context.Context) string {
	if id, ok := ctx.Value(ctxKey).(string); ok {
		return id
	}
	return ""
}
