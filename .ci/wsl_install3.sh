#!/usr/bin/env bash
set -e
LOG() { printf '\n>>> %s\n' "$*"; }
export HOME="${HOME:-/home/anon}"
LOCAL_BIN="$HOME/.local/bin"
GO_SDK="$HOME/go-sdk"
NVM_DIR="$HOME/.nvm"
export PATH="$GO_SDK/bin:$LOCAL_BIN:$PATH"
export GOPATH="$HOME/go"
. "$NVM_DIR/nvm.sh"
nvm use --lts >/dev/null 2>&1 || true

LOG "pnpm"
npm install -g pnpm
pnpm --version

LOG "uv"
curl -LsSf https://astral.sh/uv/install.sh | sh
export PATH="$LOCAL_BIN:$PATH"
uv --version

LOG "VERIFY ALL"
for t in go buf golangci-lint node npm pnpm uv rustc cargo python3 git; do
  if command -v "$t" >/dev/null 2>&1; then
    printf '%s -> %s\n' "$t" "$(command -v "$t")"
  else
    printf '%s -> MISSING\n' "$t"
  fi
done
go version
rustc --version
node --version
python3 --version
buf --version
LOG "DONE"
