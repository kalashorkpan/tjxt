# tianji · 天机学堂（Go 微服务重写版）

由 Java 微服务项目（`com.tianji`，Spring Boot 2.7 + Spring Cloud Alibaba）重构为 Go + go-zero 的在线教育平台。

## 技术栈对照

| 层次 | Java 原技术 | Go 目标技术栈 |
|---|---|---|
| 服务框架 | Spring Boot + Spring Cloud | go-zero v1.10.3 |
| 网关 | Spring Cloud Gateway | Nginx |
| 服务发现/配置 | Nacos + Consul | Etcd |
| 服务间调用 | OpenFeign | go-zero zRPC (grpc) |
| 分布式事务 | Seata | DTM |
| 关系库 | MySQL | MySQL（JSON 字段吸收 MongoDB） |
| 缓存/分布式锁 | Redis + Redisson | go-redis |
| 消息队列 | RabbitMQ | RabbitMQ (amqp091-go) |
| 日志采集 | Logstash | Vector |
| 日志检索 | Elasticsearch + Kibana | Loki + Grafana |
| 任务调度 | XXL-JOB | Asynq |
| 对象存储 | 阿里云 OSS / 腾讯云 COS | 保留云 SDK |

## 服务清单（13 个业务服务）

| 服务 | 模块 | 职责 | 数据表 |
|---|---|---|---|
| auth | tj-auth | 登录/JWT/角色/菜单/权限 | 7 |
| user | tj-user | 用户/学员/教师/员工 | 2 |
| course | tj-course | 课程/分类/目录/学科 | 15 |
| learning | tj-learning | 学习记录/笔记/积分/问答 | 8 |
| trade | tj-trade | 购物车/订单/退款 | 4 |
| pay | tj-pay | 支付/退款/渠道 | 3 |
| promotion | tj-promotion | 优惠券/兑换码 | 4 |
| exam | tj-exam | 题目 | 3 |
| media | tj-media | 文件/媒体 | 2 |
| search | tj-search | 搜索/推荐/兴趣 | 2 |
| remark | tj-remark | 点赞 | 1 |
| data | tj-data | 数据看板 | 0 |
| message | tj-message | 短信/站内信/通知 | 6 |

> tj-gateway 由 Nginx 替代；tj-api（Feign 契约）转为各服务的 zRPC proto；tj-common 转为 pkg 公共库。

## 目录结构

```
tianji/
├── app/
│   ├── user/                 # 每个服务自包含
│   │   ├── api/              # HTTP 接口（.api + goctl 生成）
│   │   │   ├── user.api
│   │   │   └── internal/{config,handler,logic,svc,types}
│   │   └── rpc/              # 服务间调用（.proto + zRPC 生成）
│   ├── course/
│   ├── learning/
│   └── ...（其余服务同理）
├── pkg/                      # 公共库（对齐 tj-common）
│   ├── errcode/              # 统一错误码（code=200 成功）
│   ├── response/             # 统一响应 {code,msg,data,requestId}
│   ├── requestid/            # 链路追踪
│   ├── page/                 # 统一分页
│   └── middleware/           # 鉴权等中间件
├── deployments/
├── Makefile
└── go.mod
```

## 服务端口与网关

Nginx 网关监听 `10010`，按前缀路由到各服务（strip 1 层前缀），端口沿用 Java 原规划：

| 前缀 | 服务 | HTTP 端口 | RPC 端口 |
|------|------|----------|---------|
| `/as` | auth | 8081 | 20081 |
| `/us` | user | 8082 | 20082 |
| `/ss` | search | 8083 | 20083 |
| `/ms` | media | 8084 | - |
| `/sms` | message | 8085 | - |
| `/cs` | course | 8086 | 20086 |
| `/ps` | pay | 8087 | 20087 |
| `/ts` | trade | 8088 | 20088 |
| `/es` | exam | 8089 | 20089 |
| `/ls` | learning | 8090 | 20090 |
| `/rs` | remark | 8091 | 20091 |
| `/prs` | promotion | 8092 | 20092 |
| `/ds` | data | 8093 | - |

> 完整端口对照见 `docs/服务端口规划.md`；网关配置见 `deployments/nginx/nginx.conf`。

路径链路：`前端 /us/users/me → Nginx strip → user(8082) /users/me`

## 快速开始

```bash
# 1. 安装工具（需 Go 1.24+）
go install github.com/zeromicro/go-zero/tools/goctl@latest
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 2. 生成代码（修改 .api/.proto 后重新执行）
make gen-api
make gen-rpc

# 3. 整理依赖 + 编译（build-bin 产出 bin/ 供脚本启动）
make tidy
make build
make build-bin

# 4. 启动单个服务（示例 user）
go run app/user/api/user.go -f app/user/api/etc/user-api.yaml

# 5. 一键启动全部 API / RPC / 网关
./scripts/start_all.sh all   # 后台启动全部 RPC + API（推荐，见 docs/使用文档.md）
make run-rpc      # 启动全部 RPC（Etcd 注册）
make run-api      # 启动全部 HTTP API
make run-gateway  # 启动 Nginx 网关（10010，需 docker）
```

## 生成 Model（需 DDL）

```bash
make gen-model DDL=app/user/model/user.sql DIR=app/user/model
```

## 关键约定

- **返回结构**：`{code, msg, data, requestId}`，成功 `code=200`，失败 `code=0`
- **链路追踪**：`requestId` header 贯穿网关 → 服务 → RPC
- **分页**：`pageNo`/`pageSize` 入参，`{total, pages, list}` 出参
- **鉴权**：JWT（auth-service 签发），`excludeLoginPaths` 白名单

## 进度

- [x] 公共库对齐（返回结构/错误码/requestId/分页/鉴权）
- [x] 13 个服务 .api 定义 + 生成（230 个 handler）
- [x] 9 个服务 zRPC proto + 生成（Feign 契约转换）
- [x] 阶段1 P0 主链路（注册登录/课程查询/搜索推荐/学习进度）
- [x] Nginx 网关（前缀路由 + StripPrefix，端口分配）
- [x] model 生成（13 服务 DDL + 自定义查询方法）
- [x] logic 层业务实现（13 服务 174 个 logic，空壳清零，全量编译通过）
- [x] DTM 事务接入（trade 下单 SAGA / pay 回调 MSG，barrier 防悬挂）
- [x] Asynq 定时任务（退款轮询 + 订单超时关闭，替换手写 ticker）
- [x] RabbitMQ 异步消息（报名/退课事件，MQ 主 + RPC 兜底）
- [x] 部署编排（基础设施一键编排 + 建库脚本，见 `docs/验收报告.md`）

> 6 阶段计划全部闭环，静态验收通过（空壳 0 / build / vet）。端到端联调流程见 `docs/验收报告.md`，完整本地启动、配置与接口调用说明见 **`docs/使用文档.md`**。
