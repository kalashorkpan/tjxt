#!/bin/bash
# 天机学堂 · 初始化 MySQL 数据库表结构（可重复执行）
# 前置：infra docker-compose 已启动，MySQL 可连接（root/root）
# 用法：./scripts/init_db.sh
# 说明：每次执行会重建以下数据库（数据清空后重新导入 DDL 与种子数据），幂等可多次运行。
set -e
cd "$(dirname "$0")/.."

export MYSQL_PWD=root
MYSQL="mysql -h127.0.0.1 -P3306 -uroot --default-character-set=utf8mb4"
echo ">> 等待 MySQL 就绪..."
for i in $(seq 1 30); do
  if $MYSQL -e "SELECT 1" >/dev/null 2>&1; then break; fi
  sleep 2
done

# 1. 重建库（tj_* 业务库 + dtm_barrier）：DROP + CREATE 保证 DDL 可重复导入
for db in tj_auth tj_user tj_course tj_learning tj_trade tj_pay tj_promotion tj_exam tj_media tj_search tj_message dtm_barrier; do
  echo ">> RESET DATABASE $db"
  $MYSQL -e "DROP DATABASE IF EXISTS \`$db\`; CREATE DATABASE \`$db\` DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
done

# 2. 导入各业务库表结构（文件名即库名）
for f in db/tj_*.sql; do
  [ -f "$f" ] || continue
  db=$(basename "$f" .sql)
  echo ">> import $f -> $db"
  $MYSQL "$db" < "$f"
done

# 3. 导入 DTM barrier 表（自带 CREATE DATABASE / USE）
echo ">> import db/dtm_barrier.sql"
$MYSQL < db/dtm_barrier.sql

# 4. 导入测试数据（如有）
if [ -f db/seed_test_data.sql ]; then
  echo ">> import db/seed_test_data.sql"
  $MYSQL < db/seed_test_data.sql
fi

echo "=== 数据库初始化完成 ==="
$MYSQL -e "SHOW DATABASES;" | grep -E 'tj_|dtm_barrier'
