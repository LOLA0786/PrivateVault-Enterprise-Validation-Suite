#!/usr/bin/env bash
set -e

echo "⬆️ Upgrade Compatibility Test"

BASE_URL="http://localhost:8080"

OLD_IMAGE="privatevault:v1"
NEW_IMAGE="privatevault:v2"

echo "Step 1: Start v1"

docker rm -f pv_test_server >/dev/null 2>&1 || true

docker run -d   --name pv_test_server   -p 8080:8080   -v pv_test_data:/data   

sleep 8

echo "Step 2: Create receipt on v1"

RECEIPT=

if [ -z "" ] || [ "" = "null" ]; then
  echo "❌ Failed on v1"
  exit 1
fi

echo "Receipt: "

echo "Step 3: Stop v1"

docker stop pv_test_server
docker rm pv_test_server

echo "Step 4: Start v2"

docker run -d   --name pv_test_server   -p 8080:8080   -v pv_test_data:/data   

sleep 8

echo "Step 5: Verify receipt on v2"

STATUS=000

if [ "" != "200" ]; then
  echo "❌ Upgrade broke compatibility"
  exit 1
fi

echo "✅ Upgrade compatibility verified"
