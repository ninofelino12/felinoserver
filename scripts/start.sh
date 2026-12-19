#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed. Install Go first, then run this script again."
  exit 1
fi

echo "Building portal..."
go build -o chromebook-portal .

echo "Starting portal..."
exec ./chromebook-portal