#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

echo "==> 1/2 构建前端 (view/)..."
cd "$ROOT_DIR/view"
if [ ! -d "node_modules" ]; then
  npm install
fi
npm run build

echo "==> 2/2 构建后端 (datacenter)..."
cd "$ROOT_DIR"
go build -o datacenter .

echo "==> 构建完成: $ROOT_DIR/datacenter ($(ls -lh "$ROOT_DIR/datacenter" | awk '{print $5}'))"
