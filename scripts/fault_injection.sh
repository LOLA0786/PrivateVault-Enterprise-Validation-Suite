#!/usr/bin/env bash
set -e

echo "⚠️ Fault Injection Test"

BASE_URL="${PV_HOST:-http://localhost}:${PV_PORT:-8080}"

fail() {
  echo "❌ $1"
  exit 1
}

echo "=== Disk Fill Test ==="

echo "Filling disk inside container..."

docker exec pv_test_server sh -c "dd if=/dev/zero of=/data/fill bs=1M count=512" || true

STATUS=$(curl -s -o /dev/null -w "%{http_code}"   -X POST "$BASE_URL/sign"   -H "Content-Type: application/json"   -d '{"tenant":"tenant_alpha","payload":"disk-test"}')

if [ "$STATUS" = "500" ] || [ "$STATUS" = "507" ]; then
  echo "✅ Disk failure handled"
else
  echo "⚠️ Unexpected status: $STATUS"
fi

echo "Cleaning disk..."
docker exec pv_test_server rm -f /data/fill

sleep 3

echo "=== Missing ENV Test ==="

echo "Restarting without encryption key..."

docker stop pv_test_server

docker rm pv_test_server

docker run -d   --name pv_test_server   -p 8080:8080   privatevault:latest || true

sleep 5

STATUS=$(curl -s -o /dev/null -w "%{http_code}"   "$BASE_URL/health")

if [ "$STATUS" != "200" ]; then
  echo "✅ Missing ENV detected"
else
  fail "Service started without required secrets"
fi

echo "♻️ Restoring environment..."

docker compose -f docker-compose.test.yml up -d

sleep 8

echo "✅ Fault injection completed"
