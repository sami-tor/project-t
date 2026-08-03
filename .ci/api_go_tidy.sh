#!/usr/bin/env bash
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$PATH"
export GOPATH="$HOME/go"
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"

echo ">>> go mod tidy (api/go)"
cd "$REPO_ROOT/api/go"
go mod tidy
echo "--- go.mod ---"
cat go.mod
echo "--- go.sum (head) ---"
head -5 go.sum 2>/dev/null || echo "(no go.sum — no deps beyond stdlib/protobuf yet)"

echo ">>> go build (api/go)"
go build ./...
echo ">>> DONE api/go"
