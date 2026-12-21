// Package authctx 提供鉴权上下文，用于在中间件与 logic 间传递当前登录用户信息。
package authctx

import (
	"context"

	"tianji/pkg/jwt"
)

type ctxKey string

const (
	userIDKey   ctxKey = "tj-user-id"
	userTypeKey ctxKey = "tj-user-type"
	roleIDKey   ctxKey = "tj-role-id"
	loginUser   ctxKey = "tj-login-user"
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

// WithRoleID 注入当前登录用户角色 ID。
func WithRoleID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, roleIDKey, id)
}

// RoleID 获取当前登录用户角色 ID。
func RoleID(ctx context.Context) int64 {
	if v, ok := ctx.Value(roleIDKey).(int64); ok {
		return v
	}
	return 0
}

// WithLoginUser 注入完整登录用户信息（来自 token 的 user payload）。
func WithLoginUser(ctx context.Context, u *jwt.LoginUser) context.Context {
	ctx = context.WithValue(ctx, loginUser, u)
	ctx = WithUserID(ctx, u.UserId)
	ctx = WithRoleID(ctx, u.RoleId)
	return ctx
}

// LoginUser 获取完整登录用户信息，未登录返回 nil。
func LoginUser(ctx context.Context) *jwt.LoginUser {
	if v, ok := ctx.Value(loginUser).(*jwt.LoginUser); ok {
		return v
	}
	return nil
}
