#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

echo "Building..."
go build -o chromebook-portal .

echo "Git status:"
git status --short

if git diff --cached --quiet && git diff --quiet; then
  echo "No changes to commit."
  exit 0
fi

git add -A
read -rp "Commit message: " MSG
git commit -m "${MSG:-Update portal}"
git push

echo "Done."