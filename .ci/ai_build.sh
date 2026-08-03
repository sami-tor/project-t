#!/usr/bin/env bash
# Lint, test, and build the Python AI workspace.
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$PATH"
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
cd "$REPO_ROOT/ai"

echo ">>> uv sync"
uv sync --frozen 2>/dev/null || uv sync

echo ">>> ruff format --check"
uv run ruff format --check .

echo ">>> ruff check"
uv run ruff check .

echo ">>> mypy"
uv run mypy src

echo ">>> pytest"
uv run pytest -q

echo ">>> DONE python ai"
