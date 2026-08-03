#!/bin/bash
# Final clean validation — runs everything from scratch
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"

echo "================================================================"
echo "  Project-T — FINAL VALIDATION (clean run)"
echo "  Phases: 1, 2, 3a, 3b, 4"
echo "================================================================"
echo ""

# ---- 1. Clean build ----
echo "=== [1/5] Clean Build (internal) ==="
cd "$ROOT/internal"
go clean -cache 2>/dev/null
go build ./... 2>&1
if [ $? -eq 0 ]; then echo "  PASS"; else echo "  FAIL"; fi
echo ""

# ---- 2. Fresh tests ----
echo "=== [2/5] Fresh Tests (internal — all 33 packages) ==="
cd "$ROOT/internal"
go test -count=1 ./... 2>&1
if [ $? -eq 0 ]; then echo "  PASS — all tests passed"; else echo "  FAIL"; fi
echo ""

# ---- 3. Lint ----
echo "=== [3/5] Lint (golangci-lint) ==="
cd "$ROOT/internal"
/home/anon/go/bin/golangci-lint run ./... 2>&1
if [ $? -eq 0 ]; then echo "  PASS — 0 issues"; else echo "  FAIL"; fi
echo ""

# ---- 4. Services build ----
echo "=== [4/5] Services Build (all 7) ==="
cd "$ROOT"
for d in services/admin services/ai-gateway services/coordinator services/gateway services/scheduler services/search services/worker; do
    (cd "$d" && go build ./... 2>&1) >/dev/null 2>&1
    if [ $? -eq 0 ]; then echo "  PASS — $d"; else echo "  FAIL — $d"; fi
done
echo ""

# ---- 5. Summary ----
echo "=== [5/5] Summary ==="
cd "$ROOT"
echo "  Commits:"
git log --oneline -5 | sed 's/^/    /'
echo ""
echo "  Files changed (Phase 4 + 3b):"
git diff --stat HEAD~2 HEAD | tail -1 | sed 's/^/    /'
echo ""
echo "  Total Go files in internal/:"
find internal -name "*.go" | wc -l | sed 's/^/    /'
echo ""
echo "  SQL migrations:"
find infra/db/migrations -name "*.sql" | wc -l | sed 's/^/    /'
echo ""
echo "================================================================"
echo "  VALIDATION COMPLETE"
echo "================================================================"
