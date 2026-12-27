# DevSecOps Pipeline

Go HTTP service (`sample-app`) with a 7-workflow GitHub Actions security pipeline: SAST, SCA, secret scanning, IaC checks, hardened container build, SBOM, GHCR publish, DAST, and policy-as-code.

## Status

[![Unit Tests & SAST](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/unit%20testing%20and%20SAST.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/unit%20testing%20and%20SAST.yml)
[![Trivy SCA](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/trivy-security.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/trivy-security.yml)
[![Secret Scan](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/secret-scanning.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/secret-scanning.yml)
[![IaC Scan](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/iac-scan.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/iac-scan.yml)
[![Container Pipeline](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/container-build-scan-publish.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/container-build-scan-publish.yml)
[![DAST](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/dast.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/dast.yml)
[![Policy Check](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/policy-check.yml/badge.svg)](https://github.com/MRathi2303/DevSecOps_Pipeline/actions/workflows/policy-check.yml)

## Pipeline Flow

```mermaid
flowchart LR
  Code["Push / PR"] --> SAST["Unit Tests + SonarQube SAST"]
  Code --> SCA["Trivy FS (SCA)"]
  Code --> Secrets["Gitleaks + Push Protection"]
  Code --> IaC["Trivy Config (IaC)"]
  Code --> Policy["OPA / Conftest"]
  Code --> Container["Build -> Trivy Image -> SBOM -> GHCR"]
  Container --> DAST["OWASP ZAP Baseline"]
```

## Stages

| Stage | Workflow | What it checks or outputs |
| --- | --- | --- |
| CI + SAST | `.github/workflows/unit testing and SAST.yml` | `go build`, `go test` (`89.3%` coverage), SonarQube Cloud |
| SCA | `.github/workflows/trivy-security.yml` | Trivy library scan, SARIF to Security tab |
| Secrets | `.github/workflows/secret-scanning.yml` | Gitleaks full history scan (paired with GitHub Push Protection) |
| IaC / Misconfig | `.github/workflows/iac-scan.yml` | `trivy config` (`HIGH`/`CRITICAL` gate), SARIF |
| Policy as Code | `.github/workflows/policy-check.yml` | Conftest rules in `policy/dockerfile.rego` and `policy/workflows.rego` |
| Container + SBOM | `.github/workflows/container-build-scan-publish.yml` | Single build, Trivy `HIGH`/`CRITICAL` gate, CycloneDX SBOM artifact, push to GHCR |
| DAST | `.github/workflows/dast.yml` | Pulls pushed SHA from GHCR, runs OWASP ZAP baseline scan, uploads HTML/JSON report |

Dependabot (`.github/dependabot.yml`) opens weekly update PRs for `gomod`, `docker`, and `github-actions`.

## Container Hardening

- Two-stage build in `Dockerfile`: compiles static binary (`CGO_ENABLED=0`) in `golang:1.27-alpine`, runs in `scratch`.
- Final image size: `13.9MB` (non-root user `65532:65532`, no shell, no OS package database).
- Copies only `ca-certificates.crt` and `/app/app`, which cleared 4 Debian `DLA-*` alerts (`tzdata`, `ca-certificates`) from `distroless/static-debian12`.
- Published image: `ghcr.io/mrathi2303/devsecops_pipeline:latest`.

## Run Locally

```bash
go test -race -cover ./...
docker build -t sample-app:local .
docker run --rm -p 8080:8080 sample-app:local
```

Endpoints:
- `GET /` — hello message
- `GET /healthz` — health check
- `GET /api/v1/items`, `POST /api/v1/items` — list and create items (UUID + payload validation)
- `GET /api/v1/items/{id}`, `DELETE /api/v1/items/{id}` — fetch and delete item
