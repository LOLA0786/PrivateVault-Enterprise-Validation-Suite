#!/usr/bin/env bash
set -e

echo "📈 Collecting Validation Metrics"

METRICS_FILE="reports/metrics.json"
TIMESTAMP=$(date -Iseconds)

PASS=true

# Check last JUnit report
LATEST=$(ls -t reports/junit/*.xml 2>/dev/null | head -1 || true)

if [ -z "$LATEST" ]; then
  PASS=false
fi

# Extract failures (simple grep)
FAILURES=$(grep -o 'failures="[0-9]*"' "$LATEST" 2>/dev/null | grep -o '[0-9]*' || echo 0)

if [ "$FAILURES" != "0" ]; then
  PASS=false
fi

# Load metrics (if exist)
OPS=$(grep "Ops/sec" reports/load_last.txt 2>/dev/null | awk '{print $2}' || echo 0)
P99=$(grep "P99" reports/latency_last.txt 2>/dev/null | awk '{print $2}' || echo 0)

ENTRY="{
  \"time\": \"$TIMESTAMP\",
  \"pass\": $PASS,
  \"failures\": $FAILURES,
  \"ops_per_sec\": $OPS,
  \"p99_ms\": $P99
}"

mkdir -p reports

if [ ! -f "$METRICS_FILE" ]; then
  echo "[]" > "$METRICS_FILE"
fi

TMP=$(mktemp)

jq ". + [$ENTRY]" "$METRICS_FILE" > "$TMP" && mv "$TMP" "$METRICS_FILE"

echo "✅ Metrics recorded"
