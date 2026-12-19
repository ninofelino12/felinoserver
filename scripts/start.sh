#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# Stop an older instance if it is still running.
pkill -f "chromebook-portal" 2>/dev/null || true
pkill -f "ttyd.*7681" 2>/dev/null || true
sleep 1

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed. Install Go first, then run this script again."
  exit 1
fi

echo "Building portal..."
go build -o chromebook-portal .

echo "Starting portal..."
exec ./chromebook-portal