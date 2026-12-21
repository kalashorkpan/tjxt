// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Redis struct {
		Addr string
		Pass string `json:",optional"`
		DB   int    `json:",default=0"`
	}
}
