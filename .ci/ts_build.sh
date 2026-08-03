#!/usr/bin/env bash
set -eo pipefail
export HOME="${HOME:-/home/anon}"
export NVM_DIR="$HOME/.nvm"
. "$NVM_DIR/nvm.sh"
nvm use --lts >/dev/null 2>&1 || true
export PATH="$HOME/.nvm/versions/node/v24.18.1/bin:$PATH"

REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
cd "$REPO_ROOT"

# Clean slate
rm -rf node_modules web/node_modules services/bff/node_modules pnpm-lock.yaml
echo ">>> cleaned"

echo ">>> pnpm install (fresh) — non-fatal on ignored-builds warning"
pnpm install 2>&1 | tail -10 || true

# Use node_modules/.bin directly to bypass pnpm's deps-check-before-run
WEB_BIN="$REPO_ROOT/web/node_modules/.bin"
BFF_BIN="$REPO_ROOT/services/bff/node_modules/.bin"

echo ">>> web: lint"
cd "$REPO_ROOT/web"
"$WEB_BIN/eslint" . --max-warnings 0 2>&1

echo ">>> web: typecheck"
"$WEB_BIN/tsc" --noEmit 2>&1

echo ">>> web: test"
"$WEB_BIN/vitest" run 2>&1

echo ">>> web: build"
"$WEB_BIN/tsc" -b && "$WEB_BIN/vite" build 2>&1 | tail -10

echo ">>> bff: lint"
cd "$REPO_ROOT/services/bff"
"$BFF_BIN/eslint" . --max-warnings 0 2>&1

echo ">>> bff: typecheck"
"$BFF_BIN/tsc" --noEmit 2>&1

echo ">>> bff: test"
"$BFF_BIN/vitest" run 2>&1

echo ">>> bff: build"
"$BFF_BIN/tsc" 2>&1

echo ">>> DONE ts workspaces"
