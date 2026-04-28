#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
COOKIE_FILE="${COOKIE_FILE:-tmp/cookies.txt}"
TS="$(date +%s)"

mkdir -p tmp
rm -f "$COOKIE_FILE"

echo "1. register"
curl -sS -X POST "$BASE_URL/api/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"user_${TS}\",\"password\":\"123456\",\"nickname\":\"测试用户\"}"
echo

echo "2. login"
curl -sS -X POST "$BASE_URL/api/login" \
  -H "Content-Type: application/json" \
  -c "$COOKIE_FILE" \
  -d "{\"username\":\"user_${TS}\",\"password\":\"123456\"}"
echo

echo "3. create topic"
TOPIC_JSON="$(curl -sS -X POST "$BASE_URL/api/topics" \
  -H "Content-Type: application/json" \
  -b "$COOKIE_FILE" \
  -d "{\"title\":\"Go 热搜自测 ${TS}\",\"content\":\"论坛热搜 Demo 自测\"}")"
echo "$TOPIC_JSON"
TOPIC_ID="$(printf '%s' "$TOPIC_JSON" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')"

echo "4. hot list"
curl -sS "$BASE_URL/api/hot?limit=10"
echo

echo "5. like"
curl -sS -X POST "$BASE_URL/api/topics/${TOPIC_ID}/like" -b "$COOKIE_FILE"
echo

echo "6. duplicate like"
curl -sS -X POST "$BASE_URL/api/topics/${TOPIC_ID}/like" -b "$COOKIE_FILE" || true
echo

echo "7. like count"
curl -sS "$BASE_URL/api/topics/${TOPIC_ID}/likes/count"
echo

echo "8. search"
curl -sS "$BASE_URL/api/topics/search?q=Go"
echo
