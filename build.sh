#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

echo "==> 1/2 构建前端 (view/)..."
cd "$ROOT_DIR/view"
if [ ! -d "node_modules" ] || [ ! -f "node_modules/.package-lock.json" ] || [ "package.json" -nt "node_modules/.package-lock.json" ] || [ "package-lock.json" -nt "node_modules/.package-lock.json" ]; then
  npm install
  touch "node_modules/.package-lock.json"
fi
npm run build

echo "==> 2/2 构建后端 (datacenter)..."
cd "$ROOT_DIR"
go build -o datacenter .

echo "==> 构建完成: $ROOT_DIR/datacenter ($(ls -lh "$ROOT_DIR/datacenter" | awk '{print $5}'))"
