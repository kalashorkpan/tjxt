// Package middleware 提供通用中间件。
package middleware

import (
	"net/http"

	"tianji/pkg/authctx"
	"tianji/pkg/jwt"
)

// OptionalAuthMiddleware 可选鉴权中间件：有 token 则验签并注入用户信息，无 token 则放行（userId=0）。
// 用于「白名单模式」服务（如 search：默认放行，仅特定接口在 logic 层要求登录）。
// 对齐 Java 网关的 AccountAuthFilter 中「白名单放行，其余验签」的反向语义。
type OptionalAuthMiddleware struct {
	tokenManager *jwt.TokenManager
}

// NewOptionalAuthMiddleware 创建可选鉴权中间件。
func NewOptionalAuthMiddleware(publicKeyPem []byte) *OptionalAuthMiddleware {
	return &OptionalAuthMiddleware{
		tokenManager: jwt.NewTokenManager(publicKeyPem, nil),
	}
}

// Handle 处理请求：有 token 则验签注入，无 token 或验签失败则放行（不注入）。
func (m *OptionalAuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get(AuthorizationHeader)
		if token != "" {
			if user, err := m.tokenManager.ParseToken(token); err == nil {
				ctx := authctx.WithLoginUser(r.Context(), user)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}
