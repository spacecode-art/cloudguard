# Architecture Decision Records

Each ADR records one significant decision: context, problem, decision,
alternatives considered, and consequences. ADRs are immutable once accepted.
To change a decision, write a new ADR that supersedes the old one.

| ADR | Title | Status |
|---|---|---|
| [ADR-001](0001-modular-monolith.md) | Modular monolith architecture | Accepted |
| [ADR-002](0002-go-for-discovery.md) | Go for resource discovery | Accepted |
| [ADR-003](0003-python-for-policy-and-remediation.md) | Python for policy evaluation and remediation | Accepted |
| [ADR-004](0004-json-schema-contracts.md) | JSON Schema for cross-language contracts | Accepted |
| [ADR-005](0005-real-aws-integration-testing.md) | Real AWS for integration testing | Accepted |

The blueprint calls for five more decisions: AWS-first, separate identities, approval-controlled remediation, Terraform desired state, and audit storage. Each gets the next free number when it is written. Numbers follow the order decisions are made, not the order the blueprint listed them.

## Template

```
# ADR-NNN: Title
- Status: Proposed | Accepted | Superseded by ADR-XXX
- Date: YYYY-MM-DD

## Context
## Problem
## Decision
## Alternatives considered
## Consequences
```
