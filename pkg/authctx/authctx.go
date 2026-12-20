// Package authctx 提供鉴权上下文，用于在中间件与 logic 间传递当前登录用户信息。
package authctx

import "context"

type ctxKey string

const (
	userIDKey   ctxKey = "tj-user-id"
	userTypeKey ctxKey = "tj-user-type"
)

// WithUserID 注入当前登录用户 ID。
func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

// UserID 获取当前登录用户 ID，未登录返回 0。
func UserID(ctx context.Context) int64 {
	if v, ok := ctx.Value(userIDKey).(int64); ok {
		return v
	}
	return 0
}

// WithUserType 注入当前登录用户类型。
func WithUserType(ctx context.Context, t int64) context.Context {
	return context.WithValue(ctx, userTypeKey, t)
}

// UserType 获取当前登录用户类型。
func UserType(ctx context.Context) int64 {
	if v, ok := ctx.Value(userTypeKey).(int64); ok {
		return v
	}
	return 0
}
