#!/usr/bin/env bash
set -e

echo "📊 Generating HTML Test Dashboard"

JUNIT_DIR="reports/junit"
HTML_DIR="reports/html"

mkdir -p "$HTML_DIR"

LATEST=$(ls -t "$JUNIT_DIR"/*.xml | head -1)

if [ -z "$LATEST" ]; then
  echo "❌ No JUnit reports found"
  exit 1
fi

OUTPUT="$HTML_DIR/report.html"

junit2html "$LATEST" "$OUTPUT"

echo "✅ HTML report: $OUTPUT"
