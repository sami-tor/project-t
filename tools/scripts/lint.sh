#!/usr/bin/env bash
# Lint all workspaces.
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$HOME/.cargo/bin:$PATH"
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh" 2>/dev/null || true
nvm use --lts >/dev/null 2>&1 || true
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

echo ">>> Go: golangci-lint"
golangci-lint run --timeout 5m ./services/... ./api/go/...

echo ">>> Go: buf lint"
( cd api/proto && buf lint )

echo ">>> Python: ruff"
( cd ai && uv run ruff format --check . && uv run ruff check . )

echo ">>> Rust: fmt + clippy"
( cd parsers && cargo fmt --all -- --check && cargo clippy --all-targets -- -D warnings )

echo ">>> TS: eslint (web + bff)"
WEB_BIN="$REPO_ROOT/web/node_modules/.bin"
BFF_BIN="$REPO_ROOT/services/bff/node_modules/.bin"
[ -x "$WEB_BIN/eslint" ] && ( cd web && "$WEB_BIN/eslint" . --max-warnings 0 ) || echo "(web: eslint not installed, run pnpm install)"
[ -x "$BFF_BIN/eslint" ] && ( cd services/bff && "$BFF_BIN/eslint" . --max-warnings 0 ) || echo "(bff: eslint not installed, run pnpm install)"

echo ">>> Markdown: markdownlint"
pnpm lint:md

echo ">>> OpenAPI: spectral"
pnpm lint:openapi

echo ">>> DONE lint"
