# Contributing to Project-T

Thank you for your interest in contributing to Project-T. This document explains how to
contribute effectively while keeping the codebase production-grade and consistent with the
documented architecture.

## 1. Read first

Before opening a pull request, please read:

1. [README.md](./README.md) — project overview and orientation.
2. [docs/17-repository-structure.md](./docs/17-repository-structure.md) — monorepo layout.
3. [docs/18-documentation-structure.md](./docs/18-documentation-structure.md) — doc conventions.
4. [docs/19-testing-strategy.md](./docs/19-testing-strategy.md) — testing expectations.
5. [docs/21-engineering-decisions.md](./docs/21-engineering-decisions.md) — the *why* behind
   decisions; do not silently contradict them.
6. [AGENTS.md](./AGENTS.md) — conventions for contributors.

## 2. Defensive scope only

Project-T is a **defensive** security platform. Contributions that add offensive tooling, scanning
evasion, or credential-harvesting capabilities will be rejected. See
[SECURITY.md](./SECURITY.md) for vulnerability reporting.

## 3. Architecture fidelity

The architecture is documented under [`docs/`](./docs). Do not modify the documented architecture
without first opening an Architecture Decision Record (ADR) under
[`docs/architecture/adr/`](./docs/architecture/adr/) and obtaining maintainer review. If a
contribution and the docs disagree, the docs are the source of truth until an ADR updates them.

## 4. Development environment

Project-T targets **Linux/macOS** for development. On Windows, use WSL2 (Ubuntu 24.04) — see
[`docs/development/setup.md`](./docs/development/setup.md) for the verified setup.

Required toolchains (see `tools/scripts/verify-tools.sh` to check your environment):

- Go ≥ 1.22 (currently 1.26.x)
- Rust stable (≥ 1.75; `rustup` recommended)
- Python ≥ 3.11 (managed by `uv`)
- Node.js LTS (managed by `nvm` or `fnm`) + pnpm
- `buf` (proto toolchain)
- `golangci-lint`

Quick start:

```bash
# from the repository root
task verify-tools     # or: make verify-tools
task generate         # buf generate + OpenAPI codegen
task lint             # lint all workspaces
task test             # test all workspaces
task build            # build all workspaces
```

If `task` is not installed, use `make <target>` (the `Makefile` mirrors the `Taskfile`).

## 5. Code style

- **Go:** `gofmt` + `golangci-lint` (config in `.golangci.yml`); table-driven tests; no
  `init()` in packages that import side effects; errors wrapped with `fmt.Errorf("...: %w", err)`.
- **Python:** `ruff` (lint + format) + `mypy --strict`; `pytest`; Pydantic for schemas.
- **Rust:** `rustfmt` + `clippy -- -D warnings`; `cargo test`; no `unwrap()` in non-test code.
- **TypeScript:** `eslint` + `prettier`; `vitest` for unit tests, `playwright` for E2E.
- **Protobuf:** `buf lint` + `buf breaking` must pass; no `Any` in public APIs.
- **Markdown:** `markdownlint` + link checking; CommonMark + GFM; Mermaid for diagrams.

Editor configuration is enforced via [`.editorconfig`](./.editorconfig).

## 6. Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `build`, `ci`, `perf`, `style`.
Scope: the affected area (e.g., `gateway`, `ai/orchestrator`, `parsers`, `docs`).

Example:

```
feat(gateway): add OIDC JWKS caching with TTL refresh

Caches JWKS from the IdP with a 15-minute TTL and refresh-on-kid-miss.
Refs docs/13-security-architecture.md §13.2.
```

## 7. Pull request process

1. Open an issue (or use an existing one) for non-trivial changes; discuss the approach first.
2. Create a branch named `<type>/<scope>-<short-desc>` (e.g., `feat/gateway-jwks-cache`).
3. Implement, add tests, update docs, regenerate code if contracts changed.
4. Run `task lint test build` locally; all must pass.
5. Open a PR against `main` using the
   [pull request template](./.github/PULL_REQUEST_TEMPLATE.md).
6. Ensure all CI checks pass; address review feedback.
7. A maintainer with write access approves and merges. Squash merges are the default.

PRs that touch public contracts (`api/`) require a breaking-change assessment via
`buf breaking` and an OpenAPI diff in CI.

## 8. Testing expectations

- Every bug fix includes a regression test.
- Every new public function/method includes unit tests.
- New providers must pass the provider conformance suite (`providers/_mock/`).
- New AI agents must include golden-set eval cases (`test/golden/`).
- No PR lowers test coverage on core engines below 80%.

## 9. Security & secrets

- **Never commit secrets.** `gitleaks` runs on every PR and as a pre-commit hook.
- Use Vault / External Secrets Operator for runtime secrets; never hardcode credentials.
- If you discover a security issue, follow [SECURITY.md](./SECURITY.md) (private disclosure).

## 10. Licensing

By contributing, you agree that your contributions are licensed under the Apache-2.0 License
(see [LICENSE](./LICENSE) and [NOTICE](./NOTICE)). Ensure all new dependencies are
license-compatible (see `tools/scripts/check-licenses.sh`).

## 11. Code of Conduct

All contributors must adhere to the [Code of Conduct](./CODE_OF_CONDUCT.md). Be excellent to each
other.

— The Project-T maintainers
