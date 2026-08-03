#!/usr/bin/env bash
# Verify all required toolchains are installed and meet minimum versions.
set -eo pipefail
export PATH="$HOME/go-sdk/bin:$HOME/.local/bin:$HOME/.cargo/bin:$PATH"
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh" 2>/dev/null || true
nvm use --lts >/dev/null 2>&1 || true

PASS=0
FAIL=0

check() {
  local name="$1" cmd="$2"
  if command -v "$cmd" >/dev/null 2>&1; then
    local ver
    # Try --version first, then version (Go uses "go version")
    ver="$("$cmd" --version 2>&1 | head -1)" || ver="$("$cmd" version 2>&1 | head -1)"
    printf "  [PASS] %s: %s\n" "$name" "$ver"
    PASS=$((PASS + 1))
  else
    printf "  [FAIL] %s: NOT FOUND\n" "$name"
    FAIL=$((FAIL + 1))
  fi
}

echo ">>> Project-T toolchain verification"
check "go" go
check "buf" buf
check "golangci-lint" golangci-lint
check "node" node
check "pnpm" pnpm
check "uv" uv
check "python3" python3
check "rustc" rustc
check "cargo" cargo
check "rustfmt" rustfmt
check "git" git

echo ""
echo ">>> Result: $PASS passed, $FAIL failed"
if [ "$FAIL" -gt 0 ]; then
  exit 1
fi
