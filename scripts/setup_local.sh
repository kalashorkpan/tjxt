#!/bin/bash
# 天机学堂 · 首次克隆后的本地环境准备（幂等，可重复执行）
# 作用：
#   1. 复制 app/*/api/etc/*-api.yaml.example -> *-api.yaml（已存在则跳过，不覆盖本地修改）
#   2. 将模板中的数据库密码 root:password 改为 infra 默认口令 root:root
#   3. 校验 keys/ 下的 JWT 密钥，缺失时生成 RSA 2048 密钥对（覆盖入库的 public_key.pem）
# 用法：make setup  或  ./scripts/setup_local.sh
set -euo pipefail
cd "$(dirname "$0")/.."

echo ">> 1/3 复制 API 配置文件模板"
created=0
kept=0
for example in app/*/api/etc/*-api.yaml.example; do
  dst="${example%.example}"
  if [ -f "$dst" ]; then
    echo "   [SKIP] $dst 已存在"
    kept=$((kept + 1))
    continue
  fi
  cp "$example" "$dst"
  # macOS / GNU sed 均可：-i.bak 后删备份
  sed -i.bak 's/root:password@/root:root@/g' "$dst"
  rm -f "$dst.bak"
  echo "   [CREATE] $dst"
  created=$((created + 1))
done
echo "   完成：新建 $created 个，保留已有 $kept 个"

echo ">> 2/3 校验 RPC 配置"
missing_rpc=0
for svc in auth user search course pay trade exam learning remark promotion; do
  cfg="app/${svc}/rpc/etc/${svc}.yaml"
  if [ ! -f "$cfg" ]; then
    echo "   [MISS] $cfg"
    missing_rpc=$((missing_rpc + 1))
  fi
done
[ "$missing_rpc" -eq 0 ] && echo "   10 个 RPC 配置齐全"

echo ">> 3/3 校验 JWT 密钥（keys/）"
mkdir -p keys
if [ ! -f keys/private_key.pem ]; then
  if ! command -v openssl >/dev/null 2>&1; then
    echo "   [ERROR] 缺少 keys/private_key.pem 且未找到 openssl，请安装 openssl 后重试" >&2
    exit 1
  fi
  echo "   [GENERATE] 生成新的 RSA 密钥对（keys/public_key.pem 会随之更新）"
  openssl genrsa -out keys/private_key.pem 2048 >/dev/null 2>&1
  chmod 600 keys/private_key.pem
  openssl rsa -in keys/private_key.pem -pubout -out keys/public_key.pem >/dev/null 2>&1
elif [ ! -f keys/public_key.pem ]; then
  if ! command -v openssl >/dev/null 2>&1; then
    echo "   [ERROR] 缺少 keys/public_key.pem 且未找到 openssl" >&2
    exit 1
  fi
  echo "   [GENERATE] 由现有私钥导出公钥 keys/public_key.pem"
  openssl rsa -in keys/private_key.pem -pubout -out keys/public_key.pem >/dev/null 2>&1
else
  echo "   [OK] keys/private_key.pem 与 keys/public_key.pem 均存在"
fi

echo ""
echo "=== 本地配置准备完成 ==="
echo "接下来执行："
echo "  make up-infra && make init-db    # 启动 MySQL/Redis/Etcd/RabbitMQ/DTM 并初始化数据库（会重建库！）"
echo "  make build-bin                   # 编译 23 个服务二进制"
echo "  ./scripts/start_all.sh all       # 后台启动全部服务"
echo "  python3 scripts/smoke_e2e.py     # 端到端冒烟（期望 17/17）"
echo "详见 docs/使用文档.md"
