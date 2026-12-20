// Package crypto 提供密码加密工具，对齐 Java 端 Spring Security BCryptPasswordEncoder。
// 两者都基于 bcrypt 算法，可互认已存的密码哈希，无需迁移密码数据。
package crypto

import "golang.org/x/crypto/bcrypt"

// HashPassword 加密密码。cost 默认 10（与 Spring Security 默认一致）。
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword 校验密码是否匹配。
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
