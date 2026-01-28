#!/usr/bin/env bash
set -e

echo "🧪 Running Tests with JUnit Report"

REPORT_DIR="reports/junit"
mkdir -p "$REPORT_DIR"

TIMESTAMP=$(date +"%Y%m%d_%H%M%S")

go test ./tests/... -v 2>&1 |   go-junit-report -set-exit-code   > "$REPORT_DIR/report_$TIMESTAMP.xml"

echo "✅ Report generated: $REPORT_DIR/report_$TIMESTAMP.xml"
