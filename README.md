# Project-T — Open-Source CTI & IOC Enrichment Platform

> **Status:** Phase 1 — Working prototype with live threat feed integration.

Project-T is a modern, open-source **Cyber Threat Intelligence (CTI) and IOC Enrichment Platform**.
It aggregates, normalizes, correlates, and scores Indicators of Compromise (IOCs) from dozens of
free and open-source intelligence sources, giving security teams a fast, explainable enrichment
pipeline without paid API keys.

Built to be modular, extensible, and self-hostable — comparable in spirit to commercial
platforms such as VirusTotal, GreyNoise, AbuseIPDB, and Abuse.ch — while remaining completely
free to run for defensive threat intelligence, SOC enrichment, and research.

## What it does today

- **IOC enrichment** — submit an IP, domain, URL, email, hash, or file and receive a normalized
  verdict, threat score, confidence, evidence, and correlations.
- **19 real provider integrations** — including free, no-API-key feeds such as:
  - `ip-api.com`, `ipaddress.to`, `worldip.io` — IP geolocation, ASN, CIDR
  - `robtex.com` — passive DNS, reverse DNS, BGP
  - `certspotter.com` — certificate transparency / subdomains
  - `subdomain.center` — subdomain enumeration
  - `openphish.com` — live phishing URL feed
  - `greensnow.co` / `blocklist.de` / `binarydefense` — IP blocklists
  - `urlhaus.abuse.ch`, `malwarebazaar.abuse.ch`, `threatfox.abuse.ch`
  - `abuseipdb.com`, `virustotal.com`, `alienvault-otx`, `ipinfo.io`, `phish-tank`,
    `google-safe-browsing`, `spamhaus`, `cybercrime-tracker`
- **Correlation engine** — extracts relationships from evidence: subdomains, passive DNS,
  ASN membership, CIDR/BGP prefixes, reverse DNS hostnames, registrars, and verdicts.
- **React + Vite dashboard** — browse IOCs, explore correlations, view AI-style analysis,
  and generate reports.
- **REST API gateway** — stateless, fast, with in-memory history and health checks.

## Live demo (local)

```bash
# 1. Start the Go gateway
cd services/gateway
go build -o gateway.exe .
./gateway.exe

# 2. Start the React frontend (in a new terminal)
cd web
npx vite

# 3. Open the dashboard
open http://localhost:5173

# 4. Enrich an IOC via the API
curl -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value": "8.8.8.8"}'
```

## Quick example

Enrich a known malicious IP from a live blocklist:

```bash
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value": "78.128.114.174"}' | jq .
```

Returns:

- `verdict`: `suspicious`
- `threat_score`, `confidence_score`, `reputation_score`, `evidence_score`
- 50+ evidence items from real providers (geo, ASN, CIDR, passive DNS, blocklists)
- 100+ correlations (ASN, CIDR, reverse DNS, passive DNS hostnames)

## Screenshots

### Dashboard

![Dashboard](screenshots/dashboard.png)

### IOCs table

![IOCs](screenshots/iocs.png)

### Correlations

![Correlations](screenshots/correlations.png)

### Enrich an IOC

![Enrich](screenshots/enrich.png)

### Providers

![Providers](screenshots/providers.png)

## Architecture

| Layer | Technology | Role |
|-------|------------|------|
| Gateway | Go 1.26 | Public REST API, provider orchestration, scoring, correlation |
| Providers | Go | Pluggable CTI feed integrations (HTTP, DNS, RSS, JSON) |
| Frontend | React + Vite + Tailwind | Dashboard, IOC browser, enricher, reports |
| Normalization | Go | IOC parsing, canonicalization, evidence normalization |
| Scoring | Go | Threat, confidence, reputation, evidence scoring |
| Correlation | Go | Relationship extraction from provider evidence |

## API endpoints

- `POST /api/v1/enrich` — enrich an IOC
- `GET /api/v1/iocs` — recent enrichment history
- `GET /api/v1/providers` — list registered providers
- `GET /healthz` / `GET /readyz` — health checks
- `GET /version` — version and build info

## Repository layout

```
├── services/gateway/        # Go REST API gateway
├── internal/                # Core packages (providers, scoring, correlation, ...)
├── web/                     # React + Vite frontend
├── docs/                    # Full architecture and design docs
├── api/                     # OpenAPI + protobuf contracts
├── .github/                 # CI workflows
└── AGENTS.md                # Contributor conventions
```

## Getting started

Requirements:
- Go 1.26+
- Node.js 20+ (for the frontend)
- pnpm or npx

```bash
# Build the gateway
cd services/gateway
go build -o gateway.exe .

# Build the frontend
cd web
npx tsc --noEmit
npx vite build

# Run tests
cd ../..
go test ./...
npx tsc --noEmit
```

## Roadmap

- [x] Repository bootstrap and workspace structure
- [x] 19 real free CTI providers
- [x] Enrichment, scoring, and correlation engines
- [x] React dashboard with real data
- [ ] Persistent database (PostgreSQL + OpenSearch)
- [ ] Async job scheduler and worker pool
- [ ] AI-driven analysis and report generation
- [ ] Kubernetes / Helm deployment
- [ ] gRPC and GraphQL APIs

## License

Apache-2.0 (open-core; a separate commercial Enterprise License track is planned).

## Disclaimer

Project-T is a defensive security platform. It is designed exclusively for legitimate threat
intelligence, SOC enrichment, threat hunting, and research use cases. It does not include, and
will not accept contributions containing, offensive tooling, scanning evasion, or credential
harvesting capabilities.
