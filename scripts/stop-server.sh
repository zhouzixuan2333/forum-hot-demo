#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ ! -f tmp/server.pid ]]; then
  echo "server is not running: tmp/server.pid not found"
  exit 0
fi

PID="$(cat tmp/server.pid)"
if kill -0 "$PID" 2>/dev/null; then
  kill "$PID"
  echo "server stopped: pid=$PID"
else
  echo "server process not found: pid=$PID"
fi

rm -f tmp/server.pid
