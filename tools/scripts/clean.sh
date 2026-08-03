#!/usr/bin/env bash
# Remove build artifacts and generated files.
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

echo ">>> Cleaning build artifacts..."
rm -rf web/dist services/bff/dist
rm -rf parsers/target
rm -rf ai/.mypy_cache ai/.ruff_cache ai/.pytest_cache
find . -name '*.test' -delete 2>/dev/null || true
find . -name '*.out' -delete 2>/dev/null || true
find . -name '*.prof' -delete 2>/dev/null || true

echo ">>> Done. node_modules/ and pnpm-lock.yaml are preserved."
echo ">>> To remove node_modules too: rm -rf node_modules web/node_modules services/bff/node_modules"
