# Security Policy

Project-T is a **defensive** security platform. This document describes how to report
vulnerabilities and the security expectations for contributors.

## 1. Supported versions

Project-T is pre-1.0. Security fixes are applied to the latest `main` and the most recent tagged
release. Once 1.0 ships, the support matrix will be published here.

| Version | Supported |
|---|---|
| `main` (development) | Yes — fixes land here first |
| Latest release tag | Yes |
| Older releases | Best effort |

## 2. Reporting a vulnerability

**Do not open a public GitHub issue for security vulnerabilities.**

Report vulnerabilities privately:

- Email: **security@project-t.dev**
- Or use GitHub's private vulnerability reporting
  (`Security` → `Report a vulnerability` on this repository).

Please include:

- A description of the issue and its impact.
- Steps to reproduce, including any proof-of-concept.
- Affected versions/commits.
- Suggested mitigation or fix (optional).

We acknowledge reports within **2 business days** and aim to issue a fix or mitigation within
**30 days** for high-severity issues. Coordinated disclosure timelines are honored.

## 3. Scope

In scope:

- The Project-T platform source code in this repository.
- Container images and Helm charts published from this repository.
- The public API surface documented in `api/`.

Out of scope:

- Vulnerabilities in third-party dependencies — report to the upstream maintainer. We will update
  our dependency pin in response.
- Issues in deployments that violate the documented hardening
  (`docs/13-security-architecture.md`).
- Offensive tooling or attack capabilities — Project-T will not include these by design.

## 4. Security architecture

The platform's security design is documented in
[`docs/13-security-architecture.md`](./docs/13-security-architecture.md) and includes Zero Trust,
least privilege, mTLS, Vault-managed secrets, SBOM generation, image signing, tamper-resistant
audit logs, and supply-chain controls. Contributors must not weaken these controls without an ADR
and maintainer approval.

## 5. Contributor expectations

- **No secrets in code, commits, images, or config.** Use Vault / External Secrets Operator.
- `gitleaks` runs on every PR; do not disable it.
- New dependencies must pass license and CVE scanning (`govulncheck`, `pip-audit`, `cargo-audit`,
  `npm audit`, Grype).
- Container images must be cosign-signed with SBOM attached (enforced in CI from Phase 16).
- Input validation is required on every external entry point.
- Do not introduce SSRF, XXE, command injection, or unsafe deserialization surfaces.

## 6. Disclosure policy

- We follow coordinated disclosure.
- Credit is given to reporters unless they prefer to remain anonymous.
- A security advisory (GitHub Security Advisories) is published with the fix release.

## 7. Contact

General security questions: **security@project-t.dev**.
For non-security issues, use [GitHub Issues](https://github.com/project-t/projectt/issues).
