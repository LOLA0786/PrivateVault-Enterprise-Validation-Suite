#!/usr/bin/env bash
set -e

echo "🔥 Chaos Test: Kill & Restart"

BASE_URL="${PV_HOST:-http://localhost}:${PV_PORT:-8080}"

echo "Generating test receipt..."

RECEIPT=$(curl -s -X POST "$BASE_URL/sign"   -H "Content-Type: application/json"   -d '{"tenant":"tenant_alpha","payload":"chaos-test"}'   | jq -r '.receipt')

if [ -z "$RECEIPT" ] || [ "$RECEIPT" = "null" ]; then
  echo "❌ Failed to generate receipt"
  exit 1
fi

echo "Receipt: $RECEIPT"

echo "💀 Killing container..."
docker kill pv_test_server

sleep 5

echo "♻️ Restarting container..."
docker start pv_test_server

sleep 8

echo "Verifying receipt after restart..."

STATUS=$(curl -s -o /dev/null -w "%{http_code}"   -X POST "$BASE_URL/verify"   -H "Content-Type: application/json"   -d "{\"tenant\":\"tenant_alpha\",\"receipt\":\"$RECEIPT\"}")

if [ "$STATUS" = "200" ]; then
  echo "✅ Resilience test passed"
else
  echo "❌ Resilience test failed: HTTP $STATUS"
  exit 1
fi
