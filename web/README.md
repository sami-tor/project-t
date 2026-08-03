# `web/` — Project-T analyst frontend

React + Vite + TypeScript + Tailwind CSS frontend for Project-T. See
[`docs/02-technology-stack.md`](../docs/02-technology-stack.md) §2.2.1 for the stack decision and
[`docs/04-detailed-component-architecture.md`](../docs/04-detailed-component-architecture.md) §4.1
for the frontend specification.

## Phase 1 status

Real Vite + React + TS + Tailwind app with a health-check page and unit tests. Full dashboards
(search, IOC detail, evidence, scores, correlation graph, AI summary, reports, jobs, admin) land
in Phase 13.

## Commands

```bash
# from web/
pnpm install
pnpm dev          # dev server on :5173 (proxies /api to :8080)
pnpm build        # production build
pnpm lint         # eslint
pnpm format:check # prettier
pnpm test         # vitest
pnpm typecheck    # tsc --noEmit
```

## Stack

| Tool | Purpose |
|---|---|
| React 18 | UI library |
| Vite 6 | build tool + dev server |
| TypeScript 5.7 | type safety |
| Tailwind CSS 3 | styling |
| Vitest | unit testing |
| ESLint 9 + Prettier | lint + format |
