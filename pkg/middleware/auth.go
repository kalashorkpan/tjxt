package middleware

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/pkg/errcode"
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

// RequestIdMiddleware 提取 requestId 注入 context
func RequestIdMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r)
	}
}

// 确保 httpx 被引用（统一响应处理可复用）
var _ = httpx.WriteJson
