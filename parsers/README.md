# `parsers/` — Rust high-performance parsers

Project-T's high-performance parsers for IOC canonicalization, URL/IDN handling, and certificate
parsing. Consumed via gRPC/WASM by the Go data plane. See
[`docs/02-technology-stack.md`](../docs/02-technology-stack.md) §2.1.2 (Rust verdict) and
[`docs/08-normalization-engine.md`](../docs/08-normalization-engine.md) §8.2 (canonicalization).

## Phase 1 status

Cargo workspace skeleton with `rustfmt` and `clippy` configured. A real `is_valid_hash` function
demonstrates the pattern for memory-safe, zero-overhead parsing of untrusted input. Full IOC/URL/
cert parsers land in Phase 6.

## Layout

```
parsers/
├── Cargo.toml                    # workspace root
├── rustfmt.toml                  # formatting config
├── README.md                     # this file
└── crates/projectt-parsers/
    ├── Cargo.toml                # crate manifest
    ├── src/lib.rs                # public API
    └── tests/basic.rs            # integration tests
```

## Commands

```bash
# from parsers/
cargo fmt --all -- --check
cargo clippy --all-targets -- -D warnings
cargo test --all
cargo build --release
```

Or from the repo root: `task lint`, `task test`, `task build` run these for all workspaces.

## Rust toolchain

- Minimum: 1.75 (currently installed in WSL2). `rustup` recommended for upgrades.
- Edition 2021.
- `unsafe_code` is forbidden at the workspace level.
- Clippy `all` is denied; `pedantic` and `cargo` are warned.
