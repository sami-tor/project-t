# `providers/` — Threat intelligence provider adapters

Each subdirectory is a provider adapter that implements the Provider Interface
(`docs/07-provider-architecture.md` §7.3). Adapters are Go packages compiled into the worker
service.

## Phase 1 status

Skeleton only. Provider adapters land in Phase 7 per the implementation plan.

## Adding a provider

1. Create `providers/<name>/` with:
   - `adapter.go` — implements the Provider interface.
   - `adapter_test.go` — unit tests with mocked HTTP responses.
   - `README.md` — provider-specific docs (auth, rate limits, coverage).
2. Register the adapter in `services/worker/internal/providers/registry.go` (Phase 7).
3. Add provider config to `infra/helm/values.yaml` (Phase 15).

See `docs/07-provider-architecture.md` for the full provider contract.
