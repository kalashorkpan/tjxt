#!/bin/bash
# 天机学堂本地联调启动脚本：启动全部 RPC + API 服务
# 用法: ./scripts/start_all.sh [rpc|api|all]
set -u
cd "$(dirname "$0")/.."

MODE="${1:-all}"
LOG_DIR="/tmp/log"
mkdir -p "$LOG_DIR"

RPC_SVCS="auth user search course pay trade exam learning remark promotion"
API_SVCS="auth user search course pay trade exam learning remark promotion data media message"

start_one() {
  local kind="$1" svc="$2"
  local bin="bin/${svc}-${kind}"
  local cfg="app/${svc}/${kind}/etc/${svc}.yaml"
  [ "$kind" = "api" ] && cfg="app/${svc}/api/etc/${svc}-api.yaml"
  if [ ! -f "$bin" ] || [ ! -f "$cfg" ]; then
    echo "[SKIP] $svc-$kind: 缺少 $bin 或 $cfg"
    return
  fi
  nohup "$bin" -f "$cfg" > "$LOG_DIR/${svc}-${kind}.log" 2>&1 &
  echo "[START] $svc-$kind (pid $!)"
}

if [ "$MODE" = "rpc" ] || [ "$MODE" = "all" ]; then
  for svc in $RPC_SVCS; do start_one rpc "$svc"; done
fi
if [ "$MODE" = "api" ] || [ "$MODE" = "all" ]; then
  for svc in $API_SVCS; do start_one api "$svc"; done
fi
echo "=== 全部启动完成，等待 3s 检查存活 ==="
sleep 3
echo "存活进程数: $(pgrep -f 'bin/.*-(rpc|api)' | wc -l | tr -d ' ')"
