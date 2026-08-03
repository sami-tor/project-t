#!/usr/bin/env bash
set -euo pipefail
LOG() { printf '\n>>> %s\n' "$*"; }
export HOME="${HOME:-/home/anon}"
LOCAL_BIN="$HOME/.local/bin"
GO_SDK="$HOME/go-sdk"
NVM_DIR="$HOME/.nvm"
export PATH="$GO_SDK/bin:$LOCAL_BIN:$PATH"
export GOPATH="$HOME/go"
mkdir -p "$LOCAL_BIN"

# 3. golangci-lint (retry; pin to a known good version)
LOG "Installing golangci-lint (retry)"
GL_VER="v2.12.2"
curl -fsSL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b "$LOCAL_BIN" "$GL_VER" || {
  LOG "golangci-lint script failed; direct download"
  curl -fsSL -o /tmp/glc.tgz "https://github.com/golangci/golangci-lint/releases/download/${GL_VER}/golangci-lint-2.12.2-linux-amd64.tar.gz"
  tar -xzf /tmp/glc.tgz -C /tmp
  cp /tmp/golangci-lint-2.12.2-linux-amd64/golangci-lint "$LOCAL_BIN/golangci-lint"
  rm -rf /tmp/glc.tgz /tmp/golangci-lint-2.12.2-linux-amd64
}
"$LOCAL_BIN/golangci-lint" --version

# 4. nvm + Node LTS + pnpm
LOG "Installing nvm + Node LTS + pnpm"
curl -fsSL https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.1/install.sh | bash
. "$NVM_DIR/nvm.sh"
nvm install --lts
nvm use --lts
node --version
npm --version
npm install -g pnpm
pnpm --version

# 5. uv
LOG "Installing uv"
curl -LsSf https://astral.sh/uv/install.sh | sh
export PATH="$LOCAL_BIN:$PATH"
uv --version

LOG "DONE"
