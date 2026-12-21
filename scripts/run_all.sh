#!/bin/bash
# 天机学堂本地联调：前台启动全部 RPC + API 服务（保持存活，等待信号）
# 用法: ./scripts/run_all.sh   （需在 run_in_background 下运行）
set -u
cd "$(dirname "$0")/.."

LOG_DIR="/tmp/log"
mkdir -p "$LOG_DIR"

RPC_SVCS="auth user search course pay trade exam learning remark promotion"
API_SVCS="auth user search course pay trade exam learning remark promotion data media message"

start_one() {
  local kind="$1" svc="$2"
  local bin="bin/${svc}-${kind}"
  local cfg="app/${svc}/rpc/etc/${svc}.yaml"
  [ "$kind" = "api" ] && cfg="app/${svc}/api/etc/${svc}-api.yaml"
  if [ ! -f "$bin" ] || [ ! -f "$cfg" ]; then
    echo "[SKIP] $svc-$kind: 缺少 $bin 或 $cfg"
    return
  fi
  "$bin" -f "$cfg" >> "$LOG_DIR/${svc}-${kind}.log" 2>&1 &
  echo "[START] $svc-$kind (pid $!)"
}

for svc in $RPC_SVCS; do start_one rpc "$svc"; done
for svc in $API_SVCS; do start_one api "$svc"; done

echo "=== 全部启动完成，等待子进程 ==="
# 保持前台运行，等待任意子进程退出或收到信号
wait
