#!/usr/bin/env bash
set -euo pipefail
LOG() { printf '\n>>> %s\n' "$*"; }

export HOME="${HOME:-/home/anon}"
LOCAL_BIN="$HOME/.local/bin"
GO_SDK="$HOME/go-sdk"
NVM_DIR="$HOME/.nvm"
mkdir -p "$LOCAL_BIN" "$GO_SDK"

# 0. bashrc PATH setup (idempotent)
if ! grep -q 'project-t env' "$HOME/.bashrc" 2>/dev/null; then
  cat >> "$HOME/.bashrc" <<'EOF'

# project-t env
export PATH="$HOME/.local/bin:$HOME/go-sdk/bin:$HOME/go/bin:$PATH"
export GOPATH="$HOME/go"
[ -s "$HOME/.nvm/nvm.sh" ] && \. "$HOME/.nvm/nvm.sh"
[ -s "$HOME/.nvm/bash_completion" ] && \. "$HOME/.nvm/bash_completion"
EOF
  echo "bashrc updated"
fi

# 1. Go (latest stable from go.dev)
LOG "Installing Go"
GO_VER=$(curl -fsSL https://go.dev/VERSION?m=text | head -n1)
echo "Go version: $GO_VER"
rm -rf "$GO_SDK" "$HOME/go"
curl -fsSL "https://go.dev/dl/${GO_VER}.linux-amd64.tar.gz" -o /tmp/go.tgz
tar -C "$HOME" -xzf /tmp/go.tgz
mv "$HOME/go" "$GO_SDK"
rm -f /tmp/go.tgz
export PATH="$GO_SDK/bin:$LOCAL_BIN:$PATH"
export GOPATH="$HOME/go"
go version

# 2. buf
LOG "Installing buf"
curl -fsSL -o "$LOCAL_BIN/buf" "https://github.com/bufbuild/buf/releases/latest/download/buf-Linux-x86_64"
chmod +x "$LOCAL_BIN/buf"
buf --version

# 3. golangci-lint
LOG "Installing golangci-lint"
curl -fsSL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b "$LOCAL_BIN"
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
