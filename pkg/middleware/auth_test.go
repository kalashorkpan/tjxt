package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tianji/pkg/authctx"
	"tianji/pkg/jwt"
)

func genTestKeys(t *testing.T) (pubPEM, privPEM []byte) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gen rsa key: %v", err)
	}
	privPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal pub: %v", err)
	}
	pubPEM = pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	return
}

func TestAuthMiddlewareExcludePath(t *testing.T) {
	pub, _ := genTestKeys(t)
	auth := NewAuthMiddleware(pub, "POST:/students/register")

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/students/register", nil)
	rec := httptest.NewRecorder()
	auth.Handle(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("exclude path should pass, got status %d", rec.Code)
	}
}

func TestAuthMiddlewareMissingToken(t *testing.T) {
	pub, _ := genTestKeys(t)
	auth := NewAuthMiddleware(pub)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	rec := httptest.NewRecorder()
	auth.Handle(next).ServeHTTP(rec, req)

	// 未登录应返回 40100 错误（body 是统一结构）
	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status %d", rec.Code)
	}
	body := rec.Body.String()
	if !contains(body, "40100") || !contains(body, "未登录") {
		t.Fatalf("expected unauthorized response, got %s", body)
	}
}

func TestAuthMiddlewareValidToken(t *testing.T) {
	pub, priv := genTestKeys(t)
	auth := NewAuthMiddleware(pub)

	tm := jwt.NewTokenManager(pub, priv)
	token, err := tm.GenerateToken(jwt.LoginUser{UserId: 999, RoleId: 2}, 5*time.Minute)
	if err != nil {
		t.Fatalf("gen token: %v", err)
	}

	var capturedUserID int64
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUserID = authctx.UserID(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req.Header.Set(AuthorizationHeader, token)
	rec := httptest.NewRecorder()
	auth.Handle(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("valid token should pass, got %d", rec.Code)
	}
	if capturedUserID != 999 {
		t.Fatalf("expected userId 999, got %d", capturedUserID)
	}
}

func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}
