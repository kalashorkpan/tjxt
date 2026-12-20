.PHONY: gen gen-api gen-rpc gen-model build test tidy run-dev

# goctl 路径，默认从 GOPATH/bin 查找
GOCTL := $(shell go env GOPATH)/bin/goctl
export PATH := $(shell go env GOPATH)/bin:$(PATH)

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

tidy:
	go mod tidy

build:
	go build ./...

test:
	go test ./...

run-dev:
	@echo ">> usage: go run app/user/api/user.go -f app/user/api/etc/user-api.yaml"
