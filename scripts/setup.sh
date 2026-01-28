#!/usr/bin/env bash
set -e

echo "🔧 PrivateVault Test Environment Setup"

# Check Docker
if ! command -v docker >/dev/null 2>&1; then
  echo "❌ Docker not found. Install Docker first."
  exit 1
fi

if ! command -v docker-compose >/dev/null 2>&1 && ! docker compose version >/dev/null 2>&1; then
  echo "❌ Docker Compose not found."
  exit 1
fi

echo "✅ Docker detected"

# Build PrivateVault image (if Dockerfile exists)
if [ -f Dockerfile ]; then
  echo "📦 Building PrivateVault image..."
  docker build -t privatevault:latest .
else
  echo "⚠️  No Dockerfile found. Skipping build."
fi

# Start environment
echo "🚀 Starting test environment..."
docker compose -f docker-compose.test.yml up -d

# Wait for service
echo "⏳ Waiting for PrivateVault to be ready..."
sleep 5

# Health check
if curl -s http://localhost:8080/health >/dev/null; then
  echo "✅ PrivateVault is healthy"
else
  echo "❌ Health check failed"
  docker compose logs privatevault
  exit 1
fi

echo "🎉 Test environment ready"
