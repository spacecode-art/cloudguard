# Architecture overview

CloudGuard is a modular monolith (see [ADR-001](../adr/0001-modular-monolith.md)): one repository and one deployable unit, with strict internal boundaries and versioned contracts between the Go and Python components ([ADR-004](../adr/0004-json-schema-contracts.md)).

> **Status:** this document describes the target design. Only the CLI skeleton, the JSON schemas and the tooling exist today. See the status table in the [README](../../README.md).

## 1. Component view

```mermaid
flowchart TD
    CLI["CLI - Go"] --> ORCH["Orchestrator - Go"]
    ORCH --> COL["Collectors - Go"]
    COL --> INV["Inventory JSON"]
    ORCH --> TF["Terraform plan JSON"]
    INV --> DRIFT["Drift detector - Go"]
    TF --> DRIFT
    INV --> POL["Policy engine - Python"]
    POL --> RISK["Risk classifier - Python"]
    RISK --> FIND["Findings JSON"]
    FIND --> PLAN["Remediation planner - Python"]
    PLAN --> APPR["Approval controller - Python"]
    APPR --> EXEC["Executor - Python"]
    EXEC --> VER["Verification - Python"]
    VER --> AUD["Audit and notifications - Python"]
```

Drift detection and policy evaluation are separate branches on purpose. Drift asks whether reality differs from intent. Policy asks whether a configuration is unsafe. Neither implies the other.

## 2. Trust boundaries and identities

Privilege separation comes from AWS IAM identities, not from application checks (ADR-001, blueprint 3.3).

```mermaid
flowchart LR
    OPR["Operator"]

    subgraph HOST["Operator machine or CI runner"]
        GO["Go component"]
        FILES[("artifacts/ JSON files")]
        PY["Python component"]
    end

    subgraph AWSACC["AWS account"]
        SCAN["Scanner role - read only"]
        REMR["Remediator role - narrow writes"]
        RES["AWS resources"]
    end

    OPR -->|"B1: commands and approval"| GO
    GO -->|"B2: writes"| FILES
    FILES -->|"B2: reads"| PY
    GO -->|"B3: assumes"| SCAN
    PY -->|"B3: assumes"| REMR
    SCAN -->|"read"| RES
    REMR -->|"write"| RES
```

| Boundary | Crosses between | Main risks |
|---|---|---|
| B1 | Operator and CLI | Spoofed identity, forged approval |
| B2 | Go and Python through files | Tampered or malformed artifacts |
| B3 | Tool and AWS | Stolen credentials, over-broad permissions |
| B4 | Source control, CI and release | Compromised dependency, action or runner |

B4 is not drawn: it covers everything that produces the code we run.

## 3. Execution modes

| Mode | AWS identity | Changes AWS? | Input | Output |
|---|---|---|---|---|
| Discovery | Scanner (read only) | No | AWS APIs | Inventory JSON |
| Evaluation | None | No | Inventory, Terraform plan, policies | Drift report, findings, remediation proposals |
| Remediation | Remediator (narrow writes) | Only when authorized | Approved proposal | Audit events, verification result |

## 4. Remediation lifecycle

```mermaid
sequenceDiagram
    actor Op as Operator
    participant CLI
    participant Plan as Planner
    participant Appr as Approval
    participant Exec as Executor
    participant AWS
    participant Ver as Verifier
    participant Aud as Audit

    Op->>CLI: plan
    CLI->>Plan: findings
    Plan-->>Op: proposal, dry run, awaiting approval
    Op->>CLI: remediate with approval
    CLI->>Appr: validate approval
    Appr-->>Aud: approval recorded
    Appr->>Exec: authorized action
    Exec->>AWS: re-read resource
    Note over Exec,AWS: Stale or changed state aborts here
    Exec->>AWS: apply change
    Exec->>Ver: trigger verification
    Ver->>AWS: re-read resource
    Ver->>Ver: re-evaluate original policy
    Ver-->>Aud: outcome recorded
    Aud-->>Op: report
```

A successful API response is not success. The verifier re-reads AWS and re-evaluates the original policy before an outcome is recorded.

## 5. Contracts

| Contract | Producer | Consumer | Schema |
|---|---|---|---|
| Inventory | Go | Python, Go drift | `schemas/inventory.schema.json` |
| Findings | Python | Go reporting, Python planner | `schemas/findings.schema.json` |
| Remediation | Python | Python | Planned (Phase 4) |

Both languages test the same fixtures against the same schemas on every CI run.
