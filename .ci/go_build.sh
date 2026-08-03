#!/usr/bin/env bash
# Build, vet, and test the entire Go workspace.
# The repo root has no go.mod (it's a workspace root only), so we target each
# module listed in go.work explicitly.
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$PATH"
export GOPATH="$HOME/go"
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
cd "$REPO_ROOT"

MODULES=(
  "api/go"
  "services/gateway"
  "services/coordinator"
  "services/search"
  "services/admin"
  "services/worker"
  "services/ai-gateway"
  "services/scheduler"
)

echo ">>> go work sync"
go work sync

for m in "${MODULES[@]}"; do
  echo ">>> go vet ./$m"
  ( cd "$m" && go vet ./... )
done

for m in "${MODULES[@]}"; do
  echo ">>> go build ./$m"
  ( cd "$m" && go build ./... )
done

for m in "${MODULES[@]}"; do
  echo ">>> go test ./$m"
  ( cd "$m" && go test -race -count=1 ./... )
done

echo ">>> DONE go workspace"
