#!/usr/bin/env bash
# Build all workspaces.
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

echo ">>> Go: build"
for m in "${MODULES[@]}"; do
  ( cd "$m" && go build ./... )
done

echo ">>> Rust: build (release)"
( cd parsers && cargo build --release )

echo ">>> TS: build (web + bff)"
WEB_BIN="$REPO_ROOT/web/node_modules/.bin"
BFF_BIN="$REPO_ROOT/services/bff/node_modules/.bin"
[ -x "$WEB_BIN/vite" ] && ( cd web && "$WEB_BIN/tsc" -b && "$WEB_BIN/vite" build ) || echo "(web: not installed)"
[ -x "$BFF_BIN/tsc" ] && ( cd services/bff && "$BFF_BIN/tsc" ) || echo "(bff: not installed)"

echo ">>> DONE build"
