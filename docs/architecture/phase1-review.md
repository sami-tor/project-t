# Phase 1 Engineering Design Review Report

**Reviewer:** Internal Engineering Design Review
**Date:** 2025-01-16
**Scope:** All files created in Phase 1 (Repository Bootstrap)
**Verdict:** **Conditional Pass** — 12 issues must be fixed before Phase 2; 8 issues are recommended improvements.

---

## Summary

| Severity | Count | Action |
|---|---|---|
| **Critical** | 4 | Must fix before Phase 2 |
| **High** | 8 | Must fix before Phase 2 |
| **Medium** | 6 | Recommended fix before Phase 2 |
| **Low** | 5 | Track for future phases |
| **Total** | 23 | |

---

## Critical Issues

### C1. `.npmrc` disables supply-chain protections
**File:** `.npmrc` (lines 1-2)
```
dangerously-allow-all-builds=true
verify-deps-before-run=false
```
**Problem:** `dangerously-allow-all-builds=true` permits any dependency to execute postinstall scripts — a known supply-chain attack vector. `verify-deps-before-run=false` disables pnpm's dependency integrity check. These were added as workarounds during bootstrap but are unacceptable in a security platform repo.
**Fix:** Remove `.npmrc` entirely. Use `onlyBuiltDependencies` in `pnpm-workspace.yaml` (already present) to explicitly allow esbuild. The `ERR_PNPM_IGNORED_BUILDS` warning is non-fatal — vite resolves its own esbuild binary at runtime.

### C2. `pnpm-workspace.yaml` has invalid placeholder text
**File:** `pnpm-workspace.yaml` (lines 5-7)
```yaml
allowBuilds:
  '@scarf/scarf': set this to true or false
  esbuild: set this to true or false
```
**Problem:** The `allowBuilds` section contains literal placeholder text (`set this to true or false`) instead of boolean values. This is invalid YAML and pnpm ignores it. The `onlyBuiltDependencies` section below it is the correct mechanism but the `allowBuilds` section is dead config.
**Fix:** Remove the `allowBuilds` section entirely. Keep `onlyBuiltDependencies` which is the correct pnpm 11 setting.

### C3. OpenAPI/Proto enum mismatch for HealthStatus
**Files:** `api/proto/projectt/v1/health.proto` (line 38), `api/openapi/openapi.yaml` (line 120)
**Problem:** Proto defines `HEALTH_STATUS_UNSPECIFIED = 0` but the OpenAPI `HealthStatus` enum omits it: `[SERVING, NOT_SERVING, DEGRADED]`. The REST and gRPC surfaces disagree.
**Fix:** Add `UNSPECIFIED` to the OpenAPI enum, or document that it's intentionally omitted from REST (REST clients never see the zero value). Choose the latter — REST responses always carry an explicit status.

### C4. `serviceSlugValue` default leaks "projectt-service" in production
**File:** `services/*/main.go` (line 76)
```go
var serviceSlugValue = "service"
```
**Problem:** If a build omits `-ldflags '-X main.serviceSlugValue=<name>'`, the service identifies as `"projectt-service"` in logs, metrics, and the root handler. This is a silent production bug.
**Fix:** Change the default to an empty string and panic in `main()` if it's empty after build. This makes a misconfigured build fail loudly at startup.

---

## High Issues

### H1. Go services: 100% code duplication (7 identical main.go files)
**Files:** All `services/*/main.go` (185 lines × 7 = 1,295 duplicated lines)
**Problem:** All 7 `main.go` files are byte-for-byte identical except the package doc comment. Any bug fix must be applied 7 times. This is the single largest quality debt in Phase 1.
**Fix:** Extract a shared `internal/server` package (Phase 2 work) — but for Phase 1, at minimum add a comment in each `main.go` pointing to the shared package plan and reduce the duplication by making `serviceSlugValue` the only per-service difference. **Decision: defer the full extraction to Phase 2 (which is "Shared Go Libraries"), but fix the per-service differentiation now.**

### H2. BFF test duplicates app creation instead of importing
**File:** `services/bff/src/index.test.ts` (lines 12-17)
**Problem:** `createApp()` redefines routes instead of importing the real app from `index.ts`. The test doesn't test the actual code — route drift is invisible.
**Fix:** Export the Hono app from `index.ts` and import it in the test. Separate the `serve()` call into a guard so it doesn't start during tests.

### H3. React `useEffect` missing AbortController cleanup
**File:** `web/src/App.tsx` (lines 12-22)
**Problem:** The `fetch` call has no abort signal or cleanup. If the component unmounts before the fetch resolves, React warns about a state update on an unmounted component.
**Fix:** Add `AbortController` and return a cleanup function.

### H4. OpenAPI/BFF/web endpoint mismatch
**Files:** `api/openapi/openapi.yaml`, `services/bff/src/index.ts` (line 21), `web/src/App.tsx` (line 13)
**Problem:** OpenAPI defines `/healthz`, `/readyz`, `/version` but the BFF implements `/api/v1/health` (not in spec) and the web app fetches it. The contract surface and implementation disagree.
**Fix:** Add `GET /api/v1/health` to the OpenAPI spec as a BFF-specific aggregate endpoint, or change the web app to call `/healthz` through the BFF. Choose the former — the BFF is a separate surface from the data-plane services.

### H5. `healthResp.Message` JSON tag is malformed
**File:** `services/*/main.go` (line 84)
```go
Message string `json:"message,omitempty"`
```
**Problem:** The JSON struct tag `json:"message,omitempty"` is incorrect — it creates a field literally named `message,omitempty` instead of applying the `omitempty` option. The correct tag is `json:"message,omitempty"` → should be `json:"message,omitempty"` — wait, the correct form is `json:"message,omitempty"` → no. The correct form is:
```go
Message string `json:"message,omitempty"`  // WRONG
```
should be:
```go
Message string `json:"message,omitempty"`  // still wrong
```
The actual correct tag is:
```go
Message string `json:"message,omitempty"`  // this is what's written
```
Let me re-examine: `json:"message,omitempty"` — the `,` separates the name from options. So `"message,omitempty"` means field name = `message`, option = `omitempty`. **Actually this IS correct.** Wait — no. The format is `json:"name,opt1,opt2"`. So `json:"message,omitempty"` means name=`message`, option=`omitempty`. This is correct!

**Revised finding:** The tag is actually correct. However, `Message` is never populated in any handler call, making it dead code. **Downgrade to L1.**

### H6. Python `HealthResponse` uses `__slots__` + manual `to_dict` instead of pydantic
**File:** `ai/src/projectt_ai/health.py` (lines 21-32)
**Problem:** Pydantic is listed as a dependency (`pyproject.toml` line 21) but `HealthResponse` uses `__slots__` and a manual `to_dict()`. This is an anti-pattern — the project decided on pydantic for schemas (CONTRIBUTING.md §5) but the first module doesn't use it.
**Fix:** Replace with a `pydantic.BaseModel` subclass. This gives validation, serialization, and JSON schema generation for free.

### H7. `golangci.yml` has duplicate `revive` entry and deprecated `exportloopref`
**File:** `.golangci.yml` (lines 21, 35, 28)
**Problem:**
1. `revive` is listed twice in the `enable` list (lines 21 and 35) — a duplicate.
2. `exportloopref` is deprecated in Go 1.22+ (the loop variable scoping change makes it unnecessary). golangci-lint v2 may warn or error on it.
**Fix:** Remove the duplicate `revive`. Remove `exportloopref` (Go 1.22+ doesn't need it).

### H8. CI `go` job uses `go vet ./...` and `go build ./...` from repo root
**File:** `.github/workflows/ci.yml` (lines 114, 122)
**Problem:** The repo root has no `go.mod` — it's a `go.work` workspace. `go vet ./...` and `go build ./...` from root will fail with "directory prefix . does not contain modules". This was discovered during local validation but the CI workflow wasn't fixed.
**Fix:** Either run `go work sync` then iterate per-module, or add a root `go.mod` that re-exports the workspace. The simplest fix is to run the commands per-module like the local `.ci/go_build.sh` does.

---

## Medium Issues

### M1. CI `docs` job duplicated between `ci.yml` and `docs.yml`
**Files:** `.github/workflows/ci.yml` (lines 199-217), `.github/workflows/docs.yml` (entire file)
**Problem:** The `docs` job in `ci.yml` and the `docs.yml` workflow are identical — both run markdownlint + lychee link check. This wastes CI minutes and can produce conflicting results.
**Fix:** Remove the `docs` job from `ci.yml` and keep the standalone `docs.yml` workflow (which also triggers on `main` pushes, not just PRs).

### M2. CI `security` job has a broken `pip-audit` step
**File:** `.github/workflows/ci.yml` (lines 243-250)
**Problem:** The `pip-audit` step uses `astral-sh/setup-uv@v3` to install uv, but then the next step `Run pip-audit` runs `uv run pip-audit --strict` — however, `uv sync` was never run in the security job (unlike the `python` job). `pip-audit` will fail because the venv isn't populated.
**Fix:** Add a `uv sync` step before `pip-audit`, or merge the pip-audit into the `python` job.

### M3. CI `licenses` job uses `continue-on-error: true`
**File:** `.github/workflows/ci.yml` (line 276)
**Problem:** The license compliance check always passes regardless of result. This is documented as "informational in Phase 1" but it means license violations are invisible.
**Fix:** Keep `continue-on-error: true` for Phase 1 but add a comment with a tracking issue/phase number for when it becomes enforced. **Acceptable for Phase 1.**

### M4. Taskfile.yml has hardcoded Node version path
**File:** `Taskfile.yml` (line 11)
```yaml
PATH: "{{.HOME}}/go-sdk/bin:{{.HOME}}/.local/bin:{{.HOME}}/.cargo/bin:{{.HOME}}/.nvm/versions/node/v24.18.1/bin:{{.PATH}}"
```
**Problem:** The Node path is hardcoded to `v24.18.1`. If Node is updated via nvm, the Taskfile breaks.
**Fix:** Source nvm in the scripts themselves (which they already do) and remove the hardcoded Node path from the Taskfile env. Or use a variable.

### M5. `lint.sh` uses `|| echo` that swallows lint failures
**File:** `tools/scripts/lint.sh` (lines 12, 26, 27, 30, 33)
**Problem:** Several lint commands use `|| echo "(...: see above)"` which converts failures into informational messages. The script exits 0 even if linting fails, making `task lint` always pass.
**Fix:** Remove the `|| echo` fallbacks. Let lint failures propagate. The script uses `set -euo pipefail` so failures will exit properly.

### M6. OpenAPI `VersionResponse` missing `service` field
**File:** `api/openapi/openapi.yaml` (lines 130-142)
**Problem:** The BFF's `/version` endpoint returns `{ version, service }` but the OpenAPI `VersionResponse` schema only has `{ version, commit, build_time, go_version }` — no `service` field.
**Fix:** Add `service` to the OpenAPI `VersionResponse` schema.

---

## Low Issues

### L1. `healthResp.Message` field is never populated (dead code)
**File:** `services/*/main.go` (line 84)
**Problem:** The `Message` field exists but no handler ever sets it. It's dead code.
**Fix:** Remove the field, or populate it in the not-serving case. **Decision: remove it — the proto's `HealthResponse.message` is the canonical field, and the REST handler should match.**

### L2. Go test coverage gaps: `run()`, `main()`, root handler untested
**File:** `services/*/main_test.go`
**Problem:** The `run()` function (server startup, shutdown, error channel) and the root `/` handler are not tested. `main()` is inherently hard to test.
**Fix:** Add a test for the root handler and a test for `run()` using a test server. **Track for Phase 2.**

### L3. Rust `is_valid_hash` lacks edge-case tests (unicode, mixed-case)
**File:** `parsers/crates/projectt-parsers/src/lib.rs`
**Problem:** No tests for unicode strings, mixed-case hex, or very long strings.
**Fix:** Add a few edge-case tests. **Minor — the current tests cover the documented contract.**

### L4. `docs.yml` workflow duplicates `ci.yml` docs job
Already covered in M1.

### L5. `.gitignore` Cargo.lock comment is misleading
**File:** `.gitignore` (lines 53-55)
```
# Note: Cargo.lock IS committed for binary crates; we keep the parsers workspace
# as a library so it is gitignored. Revisit if a binary crate is added.
```
**Problem:** The comment says "Cargo.lock IS committed for binary crates" but then says "it is gitignored". The two statements are contradictory in context. The actual behavior (gitignoring Cargo.lock for a library workspace) is correct, but the comment is confusing.
**Fix:** Reword the comment.

---

## Positive Findings

1. **Proto design** is clean — `_UNSPECIFIED` suffix, `Service` suffix, proper `go_package`.
2. **Rust workspace** config is excellent — `unsafe_code = "forbid"`, clippy `all = deny`, `pedantic = warn`.
3. **Python mypy strict** mode is enabled correctly.
4. **TypeScript strict** mode in both web and BFF.
5. **Graceful shutdown** with signal handling and timeout is production-quality.
6. **HTTP server timeouts** are properly configured (ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout).
7. **12-factor config** via env vars with sensible defaults.
8. **slog JSON logging** is the correct modern Go logging approach.
9. **ADR-0001** correctly documents the monorepo decision.
10. **CODEOWNERS** covers all areas with appropriate team ownership.
11. **Dependabot** covers all ecosystems with grouped updates.
12. **PR template** is thorough with architecture impact and defensive scope checkboxes.
13. **SECURITY.md** properly directs vulnerability reports to private channels.
14. **buf lint + buf breaking** in CI prevents contract drift.

---

## Action Plan

### Must fix before Phase 2 (Critical + High):
1. **C1:** Remove `.npmrc`
2. **C2:** Fix `pnpm-workspace.yaml` (remove `allowBuilds` placeholder)
3. **C3:** Fix OpenAPI HealthStatus enum (document UNSPECIFIED omission)
4. **C4:** Fix `serviceSlugValue` default to empty + panic
5. **H2:** Fix BFF test to import real app
6. **H3:** Add AbortController to React useEffect
7. **H4:** Add `/api/v1/health` to OpenAPI or align endpoints
8. **H6:** Replace Python `HealthResponse` with pydantic model
9. **H7:** Fix `.golangci.yml` (remove duplicate revive, remove exportloopref)
10. **H8:** Fix CI `go` job to run per-module
11. **M1:** Remove duplicate docs job from ci.yml
12. **M2:** Fix CI pip-audit step
13. **M5:** Fix lint.sh to not swallow failures
14. **M6:** Add `service` to OpenAPI VersionResponse
15. **L1:** Remove dead `healthResp.Message` field
16. **L5:** Fix Cargo.lock comment

### Track for Phase 2+:
- H1 (shared Go package — that's literally Phase 2's scope)
- L2 (Go integration tests)
- L3 (Rust edge-case tests)
- M3 (license enforcement — Phase 16)
- M4 (Taskfile Node path — minor)
