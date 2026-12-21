// Package jwt 提供 JWT 签发与解析，对齐 Java 端 auth-service 的 JwtTool。
// 签名算法 RS256（RSA 非对称），payload 字段 user 存 LoginUser。
// auth-service 持私钥签发，各业务服务持公钥验签。
package jwt

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// LoginUser 对齐 Java 端 LoginUserDTO：{userId, roleId, rememberMe}
type LoginUser struct {
	UserId     int64 `json:"userId"`
	RoleId     int64 `json:"roleId"`
	RememberMe bool  `json:"rememberMe"`
}

// PayloadUserKey 对齐 JwtConstants.PAYLOAD_USER_KEY = "user"
const PayloadUserKey = "user"

// Claims 自定义 claims，payload 里嵌 user 字段
type Claims struct {
	User LoginUser `json:"user"`
	jwt.RegisteredClaims
}

var (
	ErrInvalidToken = errors.New("无效的token")
	ErrExpiredToken = errors.New("token已过期")
)

// TokenManager 签发/解析 token
type TokenManager struct {
	privateKey []byte // RSA 私钥（PEM），签发用
	publicKey  []byte // RSA 公钥（PEM），验签用
}

// NewTokenManager 创建 token 管理器。
// privateKeyPem 可为空（仅验签的场景，如各业务服务）。
func NewTokenManager(publicKeyPem []byte, privateKeyPem []byte) *TokenManager {
	return &TokenManager{
		publicKey:  publicKeyPem,
		privateKey: privateKeyPem,
	}
}

// GenerateToken 签发 access-token，对齐 JwtTool.createToken。
// ttl 为有效期（Java 端 JWT_TOKEN_TTL = 5 分钟）。
func (m *TokenManager) GenerateToken(user LoginUser, ttl time.Duration) (string, error) {
	claims := Claims{
		User: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(m.parsePrivateKey())
}

// ParseToken 验签并解析 token，对齐 AuthUtil.parseToken。
// 返回解析出的用户信息，验签失败/过期/格式错误返回对应错误。
func (m *TokenManager) ParseToken(tokenStr string) (*LoginUser, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, ErrInvalidToken
		}
		return m.parsePublicKey(), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}
	return &claims.User, nil
}

func (m *TokenManager) parsePrivateKey() interface{} {
	key, err := jwt.ParseRSAPrivateKeyFromPEM(m.privateKey)
	if err != nil {
		return nil
	}
	return key
}

func (m *TokenManager) parsePublicKey() interface{} {
	key, err := jwt.ParseRSAPublicKeyFromPEM(m.publicKey)
	if err != nil {
		return nil
	}
	return key
}

// LoadPrivateKey 从 PEM 文件加载 RSA 私钥。
func LoadPrivateKey(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// LoadPublicKey 从 PEM 文件加载 RSA 公钥。
func LoadPublicKey(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// PublicKeyToBase64 将 PEM 公钥转为 Base64 X.509 DER 编码，
// 对齐 Java JwkController 返回 Base64.encode(publicKey.getEncoded())。
func PublicKeyToBase64(publicKeyPem []byte) (string, error) {
	block, _ := pem.Decode(publicKeyPem)
	if block == nil {
		return "", errors.New("invalid pem public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		// 兼容 PKCS1 公钥
		rsaPub, err2 := x509.ParsePKCS1PublicKey(block.Bytes)
		if err2 != nil {
			return "", err
		}
		pub = rsaPub
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

// ParseRSAPrivateKey 解析 PEM 私钥为 rsa.PrivateKey（供测试或签发使用）。
func ParseRSAPrivateKey(privateKeyPem []byte) (*rsa.PrivateKey, error) {
	return jwt.ParseRSAPrivateKeyFromPEM(privateKeyPem)
}
