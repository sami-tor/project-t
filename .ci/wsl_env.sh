#!/usr/bin/env bash
set -u
echo "=== arch ==="; uname -m
echo "=== sudo check ==="
if sudo -n true 2>/dev/null; then
  echo "sudo: passwordless"
else
  echo "sudo: NOT passwordless (or unavailable)"
fi
echo "=== existing PATH dirs ==="; printf '%s\n' "$PATH"
echo "=== ~/.local/bin ==="; [ -d "$HOME/.local/bin" ] && echo exists || echo missing
echo "=== bashrc marker ==="; grep -c 'project-t env' "$HOME/.bashrc" 2>/dev/null || echo 0
