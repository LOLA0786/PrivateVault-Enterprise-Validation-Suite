#!/usr/bin/env bash
set -e

echo "🔑 Secret Rotation Test"

BASE_URL="${PV_HOST:-http://localhost}:${PV_PORT:-8080}"

OLD_KEY="test-key-123"
NEW_KEY="test-key-456"

echo "Step 1: Start with OLD key"

docker compose -f docker-compose.test.yml down

VAULT_ENCRYPTION_KEY=$OLD_KEY \
docker compose -f docker-compose.test.yml up -d

sleep 8

echo "Step 2: Create receipt with OLD key"

OLD_RECEIPT=$(curl -s -X POST "$BASE_URL/sign" \
  -H "Content-Type: application/json" \
  -d '{"tenant":"tenant_alpha","payload":"old-key-data"}' \
  | jq -r '.receipt')

if [ -z "$OLD_RECEIPT" ] || [ "$OLD_RECEIPT" = "null" ]; then
  echo "❌ Failed creating old receipt"
  exit 1
fi

echo "Old receipt: $OLD_RECEIPT"

echo "Step 3: Rotate to NEW key"

docker compose -f docker-compose.test.yml down

VAULT_ENCRYPTION_KEY=$NEW_KEY \
docker compose -f docker-compose.test.yml up -d

sleep 8

echo "Step 4: Verify OLD receipt"

STATUS1=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$BASE_URL/verify" \
  -H "Content-Type: application/json" \
  -d "{\"tenant\":\"tenant_alpha\",\"receipt\":\"$OLD_RECEIPT\"}")

if [ "$STATUS1" != "200" ]; then
  echo "❌ Old receipt invalid after rotation"
  exit 1
fi

echo "Step 5: Create receipt with NEW key"

NEW_RECEIPT=$(curl -s -X POST "$BASE_URL/sign" \
  -H "Content-Type: application/json" \
  -d '{"tenant":"tenant_alpha","payload":"new-key-data"}' \
  | jq -r '.receipt')

if [ -z "$NEW_RECEIPT" ] || [ "$NEW_RECEIPT" = "null" ]; then
  echo "❌ Failed creating new receipt"
  exit 1
fi

echo "New receipt: $NEW_RECEIPT"

echo "Step 6: Verify NEW receipt"

STATUS2=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$BASE_URL/verify" \
  -H "Content-Type: application/json" \
  -d "{\"tenant\":\"tenant_alpha\",\"receipt\":\"$NEW_RECEIPT\"}")

if [ "$STATUS2" != "200" ]; then
  echo "❌ New receipt invalid"
  exit 1
fi

echo "✅ Secret rotation successful"
