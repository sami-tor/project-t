#!/usr/bin/env bash
# Generate Go bindings from protobuf contracts.
# Run from the repo root via: bash tools/scripts/generate.sh
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PROTO_DIR="$REPO_ROOT/api/proto"

echo ">>> buf lint"
( cd "$PROTO_DIR" && buf lint )

echo ">>> buf generate"
( cd "$PROTO_DIR" && buf generate )

echo ">>> go mod tidy (api/go)"
( cd "$REPO_ROOT/api/go" && go mod tidy )

echo ">>> DONE generate"
