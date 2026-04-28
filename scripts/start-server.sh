#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export PATH="/usr/local/go/bin:$PATH"
export SERVER_PORT="${SERVER_PORT:-8080}"
export DB_HOST="${DB_HOST:-127.0.0.1}"
export DB_PORT="${DB_PORT:-3306}"
export DB_USER="${DB_USER:-forum}"
export DB_PASSWORD="${DB_PASSWORD:-forum_demo_password}"
export DB_NAME="${DB_NAME:-forum_demo}"
export REDIS_HOST="${REDIS_HOST:-127.0.0.1}"
export REDIS_PORT="${REDIS_PORT:-6379}"
export SESSION_SECRET="${SESSION_SECRET:-forum-hot-demo-change-me}"

mkdir -p bin logs tmp

command -v go >/dev/null
redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT" ping >/dev/null

go mod tidy
go build -buildvcs=false -o bin/forum-hot-demo .

if [[ -f tmp/server.pid ]] && kill -0 "$(cat tmp/server.pid)" 2>/dev/null; then
  echo "server is already running, pid=$(cat tmp/server.pid)"
  exit 0
fi

nohup env \
  SERVER_PORT="$SERVER_PORT" \
  DB_HOST="$DB_HOST" \
  DB_PORT="$DB_PORT" \
  DB_USER="$DB_USER" \
  DB_PASSWORD="$DB_PASSWORD" \
  DB_NAME="$DB_NAME" \
  REDIS_HOST="$REDIS_HOST" \
  REDIS_PORT="$REDIS_PORT" \
  SESSION_SECRET="$SESSION_SECRET" \
  ./bin/forum-hot-demo > logs/server.log 2>&1 &

echo "$!" > tmp/server.pid
echo "server started: pid=$(cat tmp/server.pid), url=http://127.0.0.1:${SERVER_PORT}"
