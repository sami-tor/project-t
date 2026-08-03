# `services/bff/` — Backend-for-Frontend

TypeScript BFF using [Hono](https://hono.dev/) on Node.js. Aggregates gateway API calls and
provides WebSocket/SSE for live updates. See
[`docs/04-detailed-component-architecture.md`](../../docs/04-detailed-component-architecture.md)
§4.1.

## Phase 1 status

Real Hono server with `/healthz`, `/readyz`, `/version`, and `/api/v1/health` endpoints. Unit
tests via Vitest. Full gateway aggregation and WebSocket/SSE land in Phase 13.

## Commands

```bash
# from services/bff/
pnpm install
pnpm dev          # dev server with hot reload (tsx watch)
pnpm build        # compile to dist/
pnpm start        # run compiled output
pnpm lint         # eslint
pnpm test         # vitest
pnpm typecheck    # tsc --noEmit
```

## Configuration (env)

| Var | Default | Description |
|---|---|---|
| `PORT` | `3001` | HTTP listen port |
| `GATEWAY_URL` | `http://localhost:8080` | Gateway URL (Phase 13) |
