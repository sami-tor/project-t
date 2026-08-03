#!/usr/bin/env bash
# Full verification: lint + test + build + reproducibility check.
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

echo "========== VERIFY =========="
echo ">>> 1/4: lint"
bash tools/scripts/lint.sh

echo ">>> 2/4: test"
bash tools/scripts/test.sh

echo ">>> 3/4: build"
bash tools/scripts/build.sh

echo ">>> 4/4: reproducibility (buf generate is idempotent)"
( cd api/proto && buf generate )
if git diff --exit-code -- api/go/ ; then
  echo "  ✓ Generated code is up to date (no diff)"
else
  echo "  ✗ Generated code differs from committed code — run 'task generate' and commit"
  exit 1
fi

echo "========== ALL CHECKS PASSED =========="
