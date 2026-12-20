package middleware

import (
	"net/http"

	"github.com/google/uuid"
	"tianji/pkg/errcode"
	"tianji/pkg/requestid"
	"tianji/pkg/response"
)

// AuthMiddleware JWT 鉴权中间件，对齐 tj-auth 的 resource 校验
// excludePaths: 免登录白名单（如 /students/register）
// secret: JWT 签名密钥，由 auth-service 签发
type AuthMiddleware struct {
	Secret       string
	ExcludePaths []string
}

func NewAuthMiddleware(secret string, excludePaths ...string) *AuthMiddleware {
	return &AuthMiddleware{Secret: secret, ExcludePaths: excludePaths}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 白名单直接放行
		for _, p := range m.ExcludePaths {
			if r.URL.Path == p {
				next(w, r)
				return
			}
		}

		// TODO: 用 go-zero 的 jwtx 校验 token，解析 userId/type 注入 context
		// 骨架阶段仅占位，业务实现阶段补齐 JWT 校验逻辑
		token := r.Header.Get("Authorization")
		if token == "" {
			response.Fail(w, r, errcode.New("未登录"))
			return
		}
		next(w, r)
	}
}

// RequestIdMiddleware 提取 requestId 注入 context，用于链路追踪。
// 若请求头无 requestId，则生成一个 UUID。
// 签名为 func(http.Handler) http.Handler，可直接用于 go-zero 的 chain.New 全局中间件。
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
