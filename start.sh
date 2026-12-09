#!/bin/sh
# 一键本地运行（Linux / macOS）
# 用法： ./start.sh [端口] [数据目录]
set -e
PORT="${1:-8080}"
DATA_DIR="${2:-$(pwd)/data}"
cd "$(dirname "$0")"
BOARD_DIR="$(pwd)/board"
SPA_DIR="$BOARD_DIR/dist"

if [ ! -f "$SPA_DIR/index.html" ]; then
  echo "==> 构建前端（board）..."
  (cd "$BOARD_DIR" && (npm ci --no-audit --no-fund 2>/dev/null || npm install --no-audit --no-fund) && npm run build)
fi

echo "==> 编译后端..."
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o planmaster ./cmd/server

mkdir -p "$DATA_DIR"
export PORT PLAN_DATA_DIR="$DATA_DIR" SEED_DEMO=1
echo "==> 服务启动: http://0.0.0.0:$PORT   数据目录: $DATA_DIR"
echo "==> 默认账号 admin / Admin@123"
exec ./planmaster -spa "$SPA_DIR"
