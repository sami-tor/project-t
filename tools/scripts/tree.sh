#!/usr/bin/env bash
# Print the repository tree, excluding common noise directories.
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

if command -v tree >/dev/null 2>&1; then
  tree -a -I 'node_modules|.git|target|dist|.venv|__pycache__|.mypy_cache|.ruff_cache|.pytest_cache|Cargo.lock|pnpm-lock.yaml|go.work.sum' \
    --dirsfirst -L 3 "$REPO_ROOT"
else
  find "$REPO_ROOT" -maxdepth 3 \
    -not -path '*/node_modules/*' \
    -not -path '*/.git/*' \
    -not -path '*/target/*' \
    -not -path '*/dist/*' \
    -not -path '*/.venv/*' \
    -not -path '*/__pycache__/*' \
    -not -path '*/.mypy_cache/*' \
    -not -path '*/.ruff_cache/*' \
    -not -path '*/.pytest_cache/*' \
    | sort | sed "s|$REPO_ROOT|.|" | head -200
fi
