#!/usr/bin/env bash
set -euo pipefail

REPO_URL="${REPO_URL:-https://github.com/xcodego/datacenter.git}"
BRANCH="${BRANCH:-main}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT_NAME="$(basename "${BASH_SOURCE[0]}")"
DRY_RUN=0

# ==================== 忽略配置表 ====================
# 采用 rsync exclude 语法：
# - 列表中的文件和文件夹不会被远程内容覆盖
# - 也不会被 --delete 删除（未使用 --delete-excluded）
# - 根目录匹配请以 / 开头，文件夹建议以 / 结尾
# - update.sh 不在列表中：会被远端版本覆盖同步
IGNORE_LIST=(
  # 版本控制
  "/.git/"

  # 本地配置与运行数据
  "/config.yaml"
  "/meta.db"
  "/datacenter"
  "/datacenter.pid"
  "*.log"

  # 依赖与构建产物
  "/view/node_modules/"
  "/view/dist/"

  # 系统与编辑器文件
  ".DS_Store"
  ".idea/"
  ".vscode/"
)
# ==================================================

usage() {
  cat <<EOF
用法: ./${SCRIPT_NAME} [选项]

从 ${REPO_URL} 同步全部文件到脚本所在目录 (${SCRIPT_DIR})。
忽略配置表中的文件和文件夹不会被远程内容覆盖，也不会被删除；
其余本地多余文件（含 ${SCRIPT_NAME}）会随 --delete 清理并由远端重新同步。

选项:
  -b, --branch <分支>     指定要同步的分支（默认: ${BRANCH}）
  -n, --dry-run           仅预览变更，不实际修改文件
  -h, --help              显示帮助信息
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -b|--branch)
      BRANCH="$2"
      shift 2
      ;;
    -n|--dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

for cmd in git rsync; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "错误: 未找到命令 '$cmd'，请先安装。" >&2
    exit 1
  fi
done

# 禁止在 git 工作区中运行：本脚本面向非仓库部署目录同步，在仓库内执行会覆盖本地改动。
if git -C "$SCRIPT_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "错误: 禁止在 git 仓库中运行 ${SCRIPT_NAME}。" >&2
  echo "当前目录是 git 工作区: $SCRIPT_DIR" >&2
  echo "请仅在非 git 的部署目录使用本脚本，或用 git pull / 正常开发流程更新代码。" >&2
  exit 1
fi

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "==> 1/2 拉取远程仓库: $REPO_URL (分支: $BRANCH)"
git clone --depth 1 --branch "$BRANCH" --single-branch "$REPO_URL" "$TMP_DIR/repo"

# --delete：删除目标中源不存在的文件；exclude 项不会被删；update.sh 会随远端同步
RSYNC_ARGS=(-av --delete)
for pattern in "${IGNORE_LIST[@]}"; do
  RSYNC_ARGS+=(--exclude="$pattern")
done

if [[ "$DRY_RUN" -eq 1 ]]; then
  RSYNC_ARGS+=(--dry-run)
  echo "==> [DRY-RUN 模式] 仅预览，不会实际修改文件"
fi

echo "==> 2/2 同步到目录: $SCRIPT_DIR"
rsync "${RSYNC_ARGS[@]}" "$TMP_DIR/repo/" "$SCRIPT_DIR/"

if [[ "$DRY_RUN" -eq 1 ]]; then
  echo "==> 预览完成（未做任何实际修改）"
else
  echo "==> 同步完成"
fi

#end