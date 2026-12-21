// Package middleware 提供通用中间件。
package middleware

import (
	"net/http"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/google/uuid"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/jwt"
	"tianji/pkg/requestid"
	"tianji/pkg/response"
)

// AuthorizationHeader 对齐 JwtConstants.AUTHORIZATION_HEADER = "authorization"
const AuthorizationHeader = "authorization"

// AuthMiddleware JWT 鉴权中间件，对齐 Java 网关 AccountAuthFilter + 下游 UserInfoInterceptor。
// 因网关已用 Nginx 替代，验签下沉到各服务：验签 → 解析 user → 注入 userId/roleId 到 ctx。
type AuthMiddleware struct {
	tokenManager *jwt.TokenManager
	excludePaths []string // 免登录白名单，支持 Ant 风格（如 /students/register、/users/checkCellphone）
}

// NewAuthMiddleware 创建鉴权中间件。
// publicKeyPem: RSA 公钥（PEM），用于验签。
func NewAuthMiddleware(publicKeyPem []byte, excludePaths ...string) *AuthMiddleware {
	return &AuthMiddleware{
		tokenManager: jwt.NewTokenManager(publicKeyPem, nil),
		excludePaths: excludePaths,
	}
}

// Handle 处理请求鉴权。签名为 func(http.Handler) http.Handler，可用于 chain.New 全局中间件。
func (m *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. 白名单放行（对齐 isExcludePath，用 method:path 匹配）
		if m.isExclude(r) {
			next.ServeHTTP(w, r)
			return
		}

		// 2. 取 token
		token := r.Header.Get(AuthorizationHeader)
		if token == "" {
			response.Fail(w, r, errcode.ErrUnauthorized)
			return
		}

		// 3. 验签解析
		user, err := m.tokenManager.ParseToken(token)
		if err != nil {
			switch err {
			case jwt.ErrExpiredToken:
				response.Fail(w, r, errcode.ErrExpiredToken)
			default:
				response.Fail(w, r, errcode.ErrInvalidToken)
			}
			return
		}

		// 4. 注入登录用户信息到 ctx
		ctx := authctx.WithLoginUser(r.Context(), user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// isExclude 判断是否白名单路径，对齐 AccountAuthFilter.isExcludePath（Ant 匹配 method:path）
func (m *AuthMiddleware) isExclude(r *http.Request) bool {
	antPath := r.Method + ":" + r.URL.Path
	for _, pattern := range m.excludePaths {
		if matched, _ := doublestar.Match(strings.TrimPrefix(pattern, "/"), strings.TrimPrefix(antPath, "/")); matched {
			return true
		}
	}
	return false
}

// RequestIdMiddleware 提取 requestId 注入 context，用于链路追踪。
// 若请求头无 requestId，则生成一个 UUID。
func RequestIdMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestid.HeaderKey)
		if id == "" {
			id = uuid.NewString()
		}
		r = r.WithContext(requestid.WithCtx(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}
