# tianji · 电商交易微服务（Go + go-zero）

Java 微服务重构后的 Go 版本骨架（项目名：tianji）。技术栈：go-zero / Nginx / Etcd / Redis / MySQL / RabbitMQ / DTM / Loki+Grafana / Asynq / Mosquitto / Vector / Drone / Gitea。

## 目录结构

```
tianji/
├── app/                      # 业务服务
│   ├── auth/                 # 认证（签发 JWT）
│   ├── user/                 # 用户
│   ├── product/              # 商品
│   ├── order/                # 订单（DTM 事务）
│   ├── cart/                 # 购物车
│   └── payment/              # 支付
│       └── api/              # .api 定义 + goctl 生成的 handler/logic
│           └── etc/          # 服务配置（goctl 生成位置）
├── pkg/                      # 公共库
│   ├── errcode/              # 统一错误码
│   ├── response/             # 统一响应封装
│   └── middleware/           # 自定义中间件
├── deployments/docker/       # 容器编排
└── scripts/                  # 生成与运维脚本
```

## 快速开始

```bash
# 1. 安装 goctl（需 Go 1.24+）
go install github.com/zeromicro/go-zero/tools/goctl@latest

# 2. 生成 API 代码（修改 .api 后重新执行）
make gen-api

# 3. 整理依赖 + 编译
make tidy
make build

# 4. 启动单个服务（示例 user）
go run app/user/api/user.go -f app/user/api/etc/user-api.yaml
```

## 生成 Model（原 MongoDB 数据合并进 MySQL JSON）

```bash
make gen-model DDL=app/user/model/user.sql DIR=app/user/model
```

## 生成 RPC（服务间调用）

```bash
make gen-rpc PROTO=app/order/rpc/order.proto DIR=app/order/rpc
```

## 待补充（按实施路线推进）

- 各服务 logic 层的实际业务逻辑
- DTM 事务接入（order/payment）
- Asynq 定时任务 worker
- Drone 流水线与 Docker 编排
