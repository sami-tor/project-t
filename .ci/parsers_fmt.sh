#!/usr/bin/env bash
set -euo pipefail
export PATH="$HOME/.cargo/bin:$PATH"
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/parsers"
cargo fmt --all
echo ">>> formatted"
