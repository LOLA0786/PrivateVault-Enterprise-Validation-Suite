#!/usr/bin/env bash
set -e

echo "🧹 Cleaning PrivateVault Test Environment"

# Stop containers
echo "⏹️  Stopping services..."
docker compose -f docker-compose.test.yml down

# Remove volumes
echo "🗑️  Removing volumes..."
docker volume rm pv_test_data >/dev/null 2>&1 || true

# Remove dangling images
echo "🧼 Pruning unused images..."
docker image prune -f >/dev/null 2>&1 || true

# Remove reports
echo "📁 Clearing reports..."
rm -rf reports/*

echo "✅ Cleanup complete"
