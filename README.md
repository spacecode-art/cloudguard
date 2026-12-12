# CloudGuard

> Cloud drift detection and compliance remediation for AWS.

[![CI](https://github.com/spacecode-art/cloudguard/actions/workflows/ci.yml/badge.svg)](https://github.com/spacecode-art/cloudguard/actions/workflows/ci.yml)
![scope](https://img.shields.io/badge/provider-AWS-232F3E)

## Problem

Teams deploy cloud infrastructure with Infrastructure as Code (IaC), then someone changes it through the console, an API call or another automation. The running infrastructure no longer matches the code, and the change may open a security hole, such as a public S3 bucket. Scanners that only read IaC cannot see this.

CloudGuard is designed to:

1. **Discover** what exists in AWS, using read-only access.
2. **Detect drift** from the state defined in Terraform.
3. **Evaluate compliance** with policy as code.
4. **Propose remediation** without changing anything.
5. **Apply only authorized fixes**, then verify the result by reading AWS again.
6. **Record an audit trail** of every important action.

Drift and security violations are different things. A difference from Terraform is not always a vulnerability, and a vulnerability is not always drift, so CloudGuard treats them separately.

## Features

- `cloudguard whoami` shows the AWS account and principal that CloudGuard would act as.
- `cloudguard version` shows version and build information.
- A normalized inventory model with schema-validated JSON output and UTC timestamps.
- Versioned JSON Schemas for inventory and findings, tested from both Go and Python.

## Usage

```bash
make build
export AWS_PROFILE=<profile>
export AWS_REGION=<region>
./bin/cloudguard whoami
```

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | Operational failure |
| 2 | Invalid configuration or usage |

## Architecture

The diagram shows the system design. [Features](#features) lists what the current build does.

```mermaid
flowchart TD
    CLI[CLI - Go] --> ORCH[Orchestrator - Go]
    ORCH --> SCAN[Resource Scanner - Go]
    ORCH --> TF[Terraform Baseline]
    SCAN --> INV[Actual Inventory]
    TF --> DES[Desired State]
    INV --> DRIFT[Drift Detection - Go]
    DES --> DRIFT
    INV --> POL[Policy Engine - Python]
    POL --> RISK[Risk Classification - Python]
    RISK --> PLAN[Remediation Planner - Python]
    PLAN --> AUTH[Authorization]
    AUTH --> EXEC[Remediation Executor - Python]
    EXEC --> VER[Verification - Python]
    VER --> AUDIT[Audit and Notifications]
```

CloudGuard is a modular monolith: one deployable unit with clear internal boundaries. The [architecture overview](docs/architecture/overview.md) covers trust boundaries and the remediation sequence.

The design separates three execution modes using AWS IAM identities, not only application checks:

| Mode | AWS permissions | Changes AWS? |
|---|---|---|
| Discovery | Read-only identity | No |
| Evaluation | None (works on saved data) | No |
| Remediation | Separate, narrowly scoped identity | Only when authorized |

## Technology

| Layer | Choice | Why |
|---|---|---|
| CLI, discovery, drift | Go | Simple concurrency, single static binary |
| Policy and remediation | Python | Quick to write, mature validation and AWS libraries |
| Contracts between them | JSON Schema | Language-neutral, versioned, testable |
| Infrastructure | Terraform | Widely used, machine-readable plans |
| CI | GitHub Actions | Native to the repository |

## Security

- Python development dependencies install from a hash-pinned lockfile.
- GitHub Actions are pinned to commit SHAs and run with a read-only token.
- The [threat model](docs/threat-model/threat-model.md) records mitigations and residual risks.

## Development

Requires Go, Python 3.11+, `make` and [golangci-lint](https://golangci-lint.run/) v2.15.0.

```bash
make setup   # create .venv from the lockfile
make hooks   # install git pre-commit hooks
make check   # lint, type-check, test, build
make help    # list all targets
```

To change Python dependencies, edit `pyproject.toml`, run `make lock` and commit the result.

## Design decisions

- [ADR-001](docs/adr/0001-modular-monolith.md): Modular monolith architecture
- [ADR-002](docs/adr/0002-go-for-discovery.md): Go for resource discovery
- [ADR-003](docs/adr/0003-python-for-policy-and-remediation.md): Python for policy evaluation and remediation
- [ADR-004](docs/adr/0004-json-schema-contracts.md): JSON Schema for cross-language contracts
- [ADR-005](docs/adr/0005-real-aws-integration-testing.md): Real AWS for integration testing

## Scope

CloudGuard targets AWS. Other cloud providers, a web dashboard, a Kubernetes operator, ML risk scoring, multi-tenant SaaS and universal rollback are out of scope.
