# `api/openapi/` — REST contract

The OpenAPI 3.1 document `openapi.yaml` defines Project-T's external REST surface per
`docs/12-api-design.md`. It is linted with [Spectral](https://stoplight.io/open-source/spectral)
in CI.

## Phase 1 scope

- `GET /healthz`, `GET /readyz`, `GET /version` — implemented by every service.
- `GET /api/v1/iocs/{id}` — defined; returns 501 until Phase 12.

Later phases add the full enrichment, search, graph, jobs, providers, AI, admin, and exports
resources per `docs/12-api-design.md` §12.4.

## Lint

```bash
# from repo root
pnpm lint:openapi
```

Spectral uses the default `spectral:oas` ruleset. A `.spectral.yaml` will be added in Phase 12
with project-specific rules (naming, error envelope, pagination).
