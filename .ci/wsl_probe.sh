#!/usr/bin/env bash
set -u
echo "=== whoami ==="; whoami
echo "=== os ==="; head -4 /etc/os-release
echo "=== existing tools ==="
for t in go rustc cargo python3 uv node npm pnpm docker buf golangci-lint git curl wget unzip jq; do
  if command -v "$t" >/dev/null 2>&1; then
    printf '%s: %s\n' "$t" "$(command -v "$t")"
  else
    printf '%s: MISSING\n' "$t"
  fi
done
echo "=== home ==="; printf '%s\n' "$HOME"
echo "=== disk ==="; df -h "$HOME" | tail -1
echo "=== apt ==="; command -v apt-get >/dev/null 2>&1 && echo apt-get present || echo apt-get MISSING
