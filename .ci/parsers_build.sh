#!/usr/bin/env bash
# Lint, test, and build the Rust parsers workspace.
set -euo pipefail
export PATH="$HOME/.cargo/bin:$PATH"
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
cd "$REPO_ROOT/parsers"

echo ">>> cargo fmt --check"
cargo fmt --all -- --check

echo ">>> cargo clippy"
cargo clippy --all-targets -- -D warnings

echo ">>> cargo test"
cargo test --all

echo ">>> cargo build --release"
cargo build --release

echo ">>> DONE rust parsers"
