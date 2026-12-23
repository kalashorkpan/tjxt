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

## 快速开始（从 GitHub 克隆到跑通）

**前置依赖**：Go 1.24+、Docker Desktop（含 Compose v2）、MySQL 命令行客户端 `mysql`、`openssl`；冒烟脚本另需 Python 3。需本机端口 `3306 / 6379 / 2379 / 5672 / 36789 / 8081–8093 / 20081–20092 / 10010` 空闲，详见 `docs/使用文档.md` 第一节。

```bash
# 1. 克隆
git clone https://github.com/kalashorkpan/tjxt.git tianji
cd tianji

# 2. 准备本地配置与 JWT 密钥（幂等）
#    - app/*/api/etc/*-api.yaml 实际配置被 .gitignore 忽略，仓库只提供 .example
#    - setup 会复制模板、把数据库密码改为 infra 默认 root/root
#    - keys/private_key.pem 不入库，缺失时自动生成 RSA 2048 密钥对
make setup

# 3. 一键启动基础设施：MySQL / Redis / Etcd / RabbitMQ / DTM
make up-infra

# 4. 初始化数据库（⚠️ 重建 12 个库 + 导入 DDL + 种子数据；可重复执行，会清空已有数据）
make init-db

# 5. 编译 23 个服务二进制到 bin/（10 RPC + 13 API）
make build-bin

# 6. 后台启动全部服务（日志在 /tmp/log/<svc>-<api|rpc>.log）
./scripts/start_all.sh all
pgrep -f 'bin/.*-(rpc|api)' | wc -l     # 期望 23

# 7.（可选）启动 Nginx 网关，统一入口 127.0.0.1:10010
make run-gateway

# 8.（可选）端到端冒烟，期望 17/17 通过
python3 scripts/smoke_e2e.py
```

测试账号：`13800000001 / 123456`（注册接口 `POST /students/register` 也可现场新建），种子课程 `1001/1002`、优惠券 `3001`。
> `scripts/*.sh` 为 bash 脚本：macOS / Linux 直接执行；Windows 请在 WSL2 或 Git Bash 中执行（Docker Desktop 需开启 WSL2 后端）。

完整端口表、curl 调用链路、配置说明、冒烟断言与 FAQ 见 **`docs/使用文档.md`**。

停止服务：

```bash
pkill -f 'bin/.*-(rpc|api)'
docker compose -f deployments/nginx/docker-compose.yml down   # 若起了网关
make down-infra                                               # 停基础设施（保留数据卷）
```

## 开发：重新生成代码与单服务运行

```bash
# 安装代码生成工具（需 Go 1.24+）
go install github.com/zeromicro/go-zero/tools/goctl@latest
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 修改 .api / .proto 后重新生成（会覆盖骨架，先提交或暂存）
make gen-api
make gen-rpc

# 整理依赖 / 编译检查
make tidy
make build

# 启动单个服务（示例 user）
go run app/user/api/user.go -f app/user/api/etc/user-api.yaml

# 其他启动方式
make run-rpc      # 前台启动全部 RPC（Etcd 注册，Ctrl+C 一并结束）
make run-api      # 前台启动全部 HTTP API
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
