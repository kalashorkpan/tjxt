// Package main 本地联调用：用私钥签发测试 JWT token。
// 用法: go run scripts/gen_token.go <userId> <roleId>
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"tianji/pkg/jwt"
)

func main() {
	userId, _ := strconv.ParseInt(os.Args[1], 10, 64)
	roleId, _ := strconv.ParseInt(os.Args[2], 10, 64)

	priv, err := jwt.LoadPrivateKey("keys/private_key.pem")
	if err != nil {
		panic(err)
	}
	pub, err := jwt.LoadPublicKey("keys/public_key.pem")
	if err != nil {
		panic(err)
	}
	tm := jwt.NewTokenManager(pub, priv)
	token, err := tm.GenerateToken(jwt.LoginUser{UserId: userId, RoleId: roleId}, 24*time.Hour)
	if err != nil {
		panic(err)
	}
	fmt.Println(token)
}
