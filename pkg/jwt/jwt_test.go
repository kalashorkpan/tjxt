package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"
)

// 生成临时 RSA 密钥对用于测试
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

func TestGenerateAndParseToken(t *testing.T) {
	pub, priv := genTestKeys(t)
	m := NewTokenManager(pub, priv)

	user := LoginUser{UserId: 123, RoleId: 2, RememberMe: true}
	token, err := m.GenerateToken(user, 5*time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if token == "" {
		t.Fatal("token is empty")
	}

	parsed, err := m.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if parsed.UserId != 123 || parsed.RoleId != 2 || !parsed.RememberMe {
		t.Fatalf("parsed user mismatch: %+v", parsed)
	}
}

func TestParseExpiredToken(t *testing.T) {
	pub, priv := genTestKeys(t)
	m := NewTokenManager(pub, priv)

	token, err := m.GenerateToken(LoginUser{UserId: 1}, -1*time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	_, err = m.ParseToken(token)
	if err != ErrExpiredToken {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}

func TestParseInvalidToken(t *testing.T) {
	pub, priv := genTestKeys(t)
	m := NewTokenManager(pub, priv)

	_, err := m.ParseToken("not-a-valid-token")
	if err != ErrInvalidToken {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestPublicKeyToBase64(t *testing.T) {
	pub, _ := genTestKeys(t)
	base64Pub, err := PublicKeyToBase64(pub)
	if err != nil {
		t.Fatalf("to base64: %v", err)
	}
	if base64Pub == "" {
		t.Fatal("base64 pub empty")
	}
}
