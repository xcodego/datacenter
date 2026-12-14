#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

PID_FILE="$ROOT_DIR/datacenter.pid"
PORT="${PORT:-$(awk '/^[[:space:]]*port:[[:space:]]*[0-9]+/ {print $2; exit}' config.yaml 2>/dev/null || true)}"
PORT="${PORT:-3206}"

STOPPED=0

if [[ -f "$PID_FILE" ]]; then
  OLD_PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [[ -n "${OLD_PID:-}" ]]; then
    if kill -9 "$OLD_PID" 2>/dev/null; then
      echo "killed PID $OLD_PID (from $PID_FILE)"
      STOPPED=1
    else
      echo "PID $OLD_PID not running (stale pid file)"
    fi
  fi
  rm -f "$PID_FILE"
fi

PORT_PIDS="$(lsof -tiTCP:"$PORT" -sTCP:LISTEN 2>/dev/null || true)"
if [[ -n "$PORT_PIDS" ]]; then
  echo "$PORT_PIDS" | xargs kill -9 2>/dev/null || true
  echo "killed port $PORT listener(s): $(echo "$PORT_PIDS" | tr '\n' ' ')"
  STOPPED=1
fi

if [[ "$STOPPED" -eq 1 ]]; then
  echo "datacenter stopped"
else
  echo "datacenter was not running (no pid file / nothing on port $PORT)"
fi
