#!/usr/bin/env bash
set -euo pipefail
export HOME="${HOME:-/home/anon}"
export CARGO_HOME="$HOME/.cargo"
export RUSTUP_HOME="$HOME/.rustup"
mkdir -p "$CARGO_HOME/bin" "$RUSTUP_HOME"

echo ">>> Installing rustup (user-local)"
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y --default-toolchain stable --profile minimal -c rustfmt,clippy

export PATH="$CARGO_HOME/bin:$PATH"
echo ">>> rustup shows:"
rustup show
rustc --version
cargo --version
rustfmt --version
cargo clippy --version

# Add to bashrc if not already there
if ! grep -q 'project-t rust env' "$HOME/.bashrc" 2>/dev/null; then
  cat >> "$HOME/.bashrc" <<'EOF'

# project-t rust env
export CARGO_HOME="$HOME/.cargo"
export RUSTUP_HOME="$HOME/.rustup"
export PATH="$CARGO_HOME/bin:$PATH"
EOF
  echo "bashrc updated"
fi

echo ">>> DONE rustup install"
