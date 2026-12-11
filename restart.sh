#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

PID_FILE="$ROOT_DIR/datacenter.pid"
LOG_FILE="$ROOT_DIR/datacenter.log"
PORT="${PORT:-$(awk '/^[[:space:]]*port:[[:space:]]*[0-9]+/ {print $2; exit}' config.yaml 2>/dev/null || true)}"
PORT="${PORT:-3206}"

if [[ "${1:-}" == "--build" ]]; then
  echo "Building datacenter..."
  go build -o datacenter .
  codesign --force --sign "datacenter-local-codesign" --identifier com.kent.datacenter datacenter
fi

if [[ ! -x "$ROOT_DIR/datacenter" ]]; then
  echo "Error: $ROOT_DIR/datacenter not found or not executable. Run './restart.sh --build' first." >&2
  exit 1
fi

# 1) 强制结束旧进程（PID 文件 + 端口监听进程）
if [[ -f "$PID_FILE" ]]; then
  OLD_PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [[ -n "$OLD_PID" ]]; then
    kill -9 "$OLD_PID" 2>/dev/null || true
  fi
fi
lsof -tiTCP:"$PORT" -sTCP:LISTEN 2>/dev/null | xargs kill -9 2>/dev/null || true
sleep 0.5

# 2) 新 session 脱离进程组启动，并将 PID 写入 datacenter.pid
python3 - "$ROOT_DIR" "$PID_FILE" "$LOG_FILE" <<'PY'
import os, sys

root_dir, pid_file, log_file = sys.argv[1], sys.argv[2], sys.argv[3]
os.chdir(root_dir)
pid = os.fork()
if pid > 0:
    with open(pid_file, "w") as f:
        f.write(f"{pid}\n")
    sys.exit(0)

os.setsid()
log = open(log_file, "ab", buffering=0)
os.dup2(log.fileno(), 1)
os.dup2(log.fileno(), 2)
os.execve("./datacenter", ["./datacenter"], os.environ)
PY

NEW_PID="$(cat "$PID_FILE")"
sleep 1
if kill -0 "$NEW_PID" 2>/dev/null; then
  echo "datacenter restarted (PID: $NEW_PID, port: $PORT, log: $LOG_FILE)"
else
  echo "datacenter failed to start, check $LOG_FILE" >&2
  exit 1
fi
