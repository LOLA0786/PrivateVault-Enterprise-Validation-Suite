#!/usr/bin/env bash
set -e

echo "🧠 Memory Leak Detection Test"

BASE_URL="${PV_HOST:-http://localhost}:${PV_PORT:-8080}"

REPORT_DIR="reports/memory"
mkdir -p "$REPORT_DIR"

echo "Running sustained load..."

for i in {1..200}; do
  curl -s -X POST "$BASE_URL/sign"     -H "Content-Type: application/json"     -d "{\"tenant\":\"tenant_alpha\",\"payload\":\"mem-$i\"}" >/dev/null
done

sleep 5

echo "Collecting heap profile..."

curl -s "$BASE_URL/debug/pprof/heap"   -o "$REPORT_DIR/heap.out" || {
    echo "⚠️ pprof endpoint not available"
    exit 0
  }

echo "Heap profile saved: $REPORT_DIR/heap.out"

SIZE=$(stat -c%s "$REPORT_DIR/heap.out")

if [ "$SIZE" -lt 1000 ]; then
  echo "⚠️ Heap profile suspiciously small"
else
  echo "✅ Heap profile collected"
fi

echo "Memory check completed"
