#!/usr/bin/env bash
set -euo pipefail

# ───────────────────────────────────────────────────────────
# Orchestrator for citizen-portal-go
# Usage: ./run.sh [command]
# Commands: build | test | run | docker-build | deploy-cloudrun | deploy-vercel | clean | all
# ───────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

BINARY="bin/citizen-portal-go"

case "${1:-help}" in
  build)
    echo "🔨 Building..."
    go build -ldflags="-s -w" -o "$BINARY" ./cmd/server
    echo "✅ Binary: $BINARY"
    ;;

  test)
    echo "🧪 Running tests..."
    go test -v -count=1 ./...
    ;;

  test-race)
    echo "🧪 Running tests (race detector)..."
    go test -race -count=1 ./...
    ;;

  run)
    echo "🚀 Running server..."
    go run ./cmd/server
    ;;

  docker-build)
    echo "🔨 Building Docker image..."
    docker build -t citizen-portal-go:latest .
    echo "✅ Image: citizen-portal-go:latest"
    ;;

  deploy-cloudrun)
    echo "🌩️  Deploying to Cloud Run..."
    exec ./scripts/deploy-cloudrun.sh
    ;;

  deploy)
    echo "🌩️  Deploying..."
    exec ./scripts/deploy-cloudrun.sh
    ;;

  clean)
    echo "🧹 Cleaning..."
    rm -rf bin/
    go clean -cache
    echo "✅ Clean"
    ;;

  all)
    echo "🔨 Build + Test + Docker Build..."
    ./run.sh build
    ./run.sh test
    ./run.sh docker-build
    echo "✅ All done!"
    ;;

  help|*)
    echo "Usage: ./run.sh [command]"
    echo ""
    echo "Commands:"
    echo "  build          Build Go binary"
    echo "  test           Run all tests"
    echo "  test-race      Run tests with race detector"
    echo "  run            Start server locally"
    echo "  docker-build   Build Docker image"
    echo "  deploy         Deploy to Cloud Run"
    echo "  clean          Remove build artifacts"
    echo "  all            build + test + docker-build"
    ;;
esac
