#!/usr/bin/env bash
# Test all workspaces.
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$HOME/.cargo/bin:$PATH"
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh" 2>/dev/null || true
nvm use --lts >/dev/null 2>&1 || true
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

MODULES=(
  "api/go" "services/gateway" "services/coordinator" "services/search"
  "services/admin" "services/worker" "services/ai-gateway" "services/scheduler"
)

echo ">>> Go: test"
for m in "${MODULES[@]}"; do
  ( cd "$m" && go test -race -count=1 ./... )
done

echo ">>> Python: pytest"
( cd ai && uv run pytest -q )

echo ">>> Rust: test"
( cd parsers && cargo test --all )

echo ">>> TS: vitest (web + bff)"
WEB_BIN="$REPO_ROOT/web/node_modules/.bin"
BFF_BIN="$REPO_ROOT/services/bff/node_modules/.bin"
[ -x "$WEB_BIN/vitest" ] && ( cd web && "$WEB_BIN/vitest" run ) || echo "(web: vitest not installed)"
[ -x "$BFF_BIN/vitest" ] && ( cd services/bff && "$BFF_BIN/vitest" run ) || echo "(bff: vitest not installed)"

echo ">>> DONE test"
