.PHONY: gen gen-api gen-rpc gen-model build build-bin test tidy run-dev run-api run-rpc run-gateway up-infra init-db down-infra setup

# goctl 路径，默认从 GOPATH/bin 查找
GOCTL := $(shell go env GOPATH)/bin/goctl
export PATH := $(shell go env GOPATH)/bin:$(PATH)

BIN_DIR := bin
API_SVCS := auth user search media message course pay trade exam learning remark promotion data
RPC_SVCS := auth user search course pay trade exam learning remark promotion

# 生成 API 服务骨架（遍历所有 .api 文件）
gen-api:
	@for f in $$(find app -name "*.api"); do \
		dir=$$(dirname $$f); \
		echo ">> gen api: $$f"; \
		$(GOCTL) api go -api $$f -dir $$dir --style gozero; \
	done

# 生成 RPC 服务骨架（遍历所有 .proto 文件）
gen-rpc:
	@for p in $$(find app -name "*.proto"); do \
		dir=$$(dirname $$p); \
		echo ">> gen rpc: $$p"; \
		$(GOCTL) rpc protoc $$p --go_out=$$dir --go-grpc_out=$$dir --zrpc_out=$$dir -m; \
	done

# 生成 model（需先准备 DDL）
gen-model:
	@echo ">> usage: make gen-model DDL=path/to.sql DIR=app/xxx/model"
	@if [ -n "$(DDL)" ] && [ -n "$(DIR)" ]; then \
		$(GOCTL) model mysql ddl -src $(DDL) -dir $(DIR) -c; \
	fi

gen: gen-api gen-rpc

# 首次克隆后准备本地配置与 JWT 密钥（幂等，可重复执行）
setup:
	./scripts/setup_local.sh

tidy:
	go mod tidy

build:
	go build ./...

# 编译全部服务二进制到 bin/（供 scripts/start_all.sh / run_all.sh 使用）
build-bin:
	@mkdir -p $(BIN_DIR)
	@for svc in $(API_SVCS); do \
		echo ">> build $$svc-api"; \
		go build -o $(BIN_DIR)/$$svc-api ./app/$$svc/api || exit 1; \
	done
	@for svc in $(RPC_SVCS); do \
		echo ">> build $$svc-rpc"; \
		go build -o $(BIN_DIR)/$$svc-rpc ./app/$$svc/rpc || exit 1; \
	done
	@echo ">> build-bin done: $$(ls $(BIN_DIR) | wc -l | tr -d ' ') binaries"

test:
	go test ./...

run-dev:
	@echo ">> usage: go run app/user/api/user.go -f app/user/api/etc/user-api.yaml"

# 启动所有 HTTP API 服务（前台阻塞，Ctrl+C 一并结束）
run-api:
	@pids=""; \
	for svc in auth user search media message course pay trade exam learning remark promotion data; do \
		echo ">> start $$svc api"; \
		go run app/$$svc/api/$$svc.go -f app/$$svc/api/etc/$$svc-api.yaml & \
		pids="$$pids $$!"; \
	done; \
	trap 'kill $$pids 2>/dev/null' INT TERM; \
	wait

# 启动所有 RPC 服务（前台阻塞，Ctrl+C 一并结束）
run-rpc:
	@pids=""; \
	for svc in auth user search course pay trade exam learning remark promotion; do \
		echo ">> start $$svc rpc"; \
		go run app/$$svc/rpc/$$svc.go -f app/$$svc/rpc/etc/$$svc.yaml & \
		pids="$$pids $$!"; \
	done; \
	trap 'kill $$pids 2>/dev/null' INT TERM; \
	wait

# 启动 Nginx 网关（需先 run-api，且本机 docker daemon 运行）
run-gateway:
	docker compose -f deployments/nginx/docker-compose.yml up -d

# 一键拉起基础设施（MySQL/Redis/Etcd/RabbitMQ/DTM）
up-infra:
	docker compose -f deployments/infra/docker-compose.yml up -d

# 初始化业务库表结构（需先 up-infra）
init-db:
	./scripts/init_db.sh

# 停止基础设施
down-infra:
	docker compose -f deployments/infra/docker-compose.yml down
