# `infra/` — Infrastructure & DevSecOps

Holds all infrastructure-as-code, container definitions, Helm charts, Kubernetes manifests,
Terraform, observability config, SBOM outputs, and infra scripts. See
[`docs/15-observability.md`](../docs/15-observability.md),
[`docs/16-deployment-architecture.md`](../docs/16-deployment-architecture.md), and
[`docs/17-repository-structure.md`](../docs/17-repository-structure.md) §17.2.6.

## Phase 1 status

Skeleton directories with READMEs only. Docker, Helm, Terraform, and observability configs
land in Phase 15–16.

## Layout

```
infra/
├── docker/           # Dockerfiles per service (Phase 15)
├── helm/             # Helm charts (Phase 15)
├── k8s/              # raw Kubernetes manifests (Phase 15)
├── terraform/        # IaC for cloud resources (Phase 16)
├── sbom/             # generated SBOM artifacts (gitignored)
├── observability/    # Prometheus rules, Grafana dashboards, OTel config (Phase 14)
└── scripts/          # infra helper scripts
```
