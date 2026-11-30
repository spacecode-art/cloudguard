# Threat model (initial)

- **Version:** 0.1, Phase 0
- **Method:** STRIDE applied at each trust boundary (see [architecture overview](../architecture/overview.md))
- **Status key:** *Implemented* means evidence exists in this repository. *Planned (Phase N)* means the control is designed but not built.

This is a living document. Each phase that adds a capability must also update the threats it introduces.

## 1. Scope and assumptions

In scope: the CloudGuard CLI, Go and Python components, the artifacts they exchange, the AWS identities they use, and the build and release pipeline.

Assumptions:
- Operators are authenticated to AWS through their own organization's controls.
- The AWS account used for remediation is a dedicated sandbox in the initial release.
- The operator's workstation or CI runner is not already fully compromised (see residual risks).

## 2. Assets

| Asset | Why it matters |
|---|---|
| Scanner and Remediator credentials | Remediator credentials can modify cloud resources |
| Inventory and findings files | Describe the security posture of an account, and drive remediation proposals |
| Policy files | Define what counts as a violation and which remediation is allowed |
| Terraform plan files | May contain sensitive values |
| Audit records | Evidence of what was changed, by whom, and why |
| Source, dependencies and release artifacts | Compromise here compromises every user |

## 3. Threats and mitigations

| ID | STRIDE | Threat | Impact | Mitigation | Status |
|---|---|---|---|---|---|
| T1 | Tampering | Compromised or buggy scanner reports false data | Wrong findings, wrong remediation | Read-only scanner role. Executor re-reads AWS and never trusts inventory alone. Verifier re-queries AWS independently | Planned (Phases 1, 4) |
| T2 | Tampering, Elevation | Malicious or unsafe policy file triggers harmful remediation | Unwanted changes in AWS | Safe YAML loading, policy JSON Schema, fixed operator set, no code evaluation, policy changes reviewed by PR | Planned (Phase 3) |
| T3 | Spoofing, Elevation | Stolen long-lived credentials | Unauthorized changes | Short-lived STS credentials through IAM roles. No AWS keys in the repository or CI | Partly implemented: no AWS credentials exist in the repo or CI today. Roles Planned (Phases 1, 5) |
| T4 | Tampering | Duplicate or concurrent remediation of one resource | Conflicting changes | Idempotent actions and a per-resource lock | Planned (Phase 4) |
| T5 | Tampering | Stale finding acted on after the resource changed | Incorrect modification | Revalidate resource state immediately before mutation. Abort with `RESOURCE_CHANGED` | Planned (Phase 4) |
| T6 | Spoofing, Tampering | Compromised CI action, runner or workflow | Poisoned build or leaked token | Actions pinned to commit SHAs, `permissions: contents: read`, `persist-credentials: false`, `pull_request` trigger only, Dependabot cooldown | Implemented (see `.github/`). OIDC for AWS Planned (Phase 6) |
| T7 | Tampering | Malicious or swapped dependency | Code execution on developer machines and CI | Hash-pinned Python lockfile installed with `--require-hashes`, Go checksums in `go.sum`, SHA-pinned pre-commit hooks | Implemented. SBOM and artifact signing Planned (Phase 6) |
| T8 | Spoofing, Repudiation | Forged or replayed approval | Unauthorized remediation | Approval bound to one proposal, resource and action. Authenticated identity from STS, time-limited, invalidated when stale | Planned (Phase 4). A bare boolean flag is explicitly not sufficient |
| T9 | Tampering, Repudiation | Audit records altered or deleted | Loss of evidence | Structured events, append-only storage such as S3 Object Lock | Planned (Phase 6) |
| T10 | Tampering | Artifact files modified between Go and Python stages | Forged findings or proposals | Strict schemas with unknown fields rejected. Validate on every read. Restrictive file permissions. Record content digests in audit events | Partly implemented: schemas and contract tests exist. Validate-on-read and permissions Planned (Phases 1, 3) |
| T11 | Information disclosure | Secrets or sensitive config leak through inventory, plans or logs | Credential or data exposure | Collect only needed attributes. Never log credentials. Protect plan files | Partly implemented: `.gitignore` excludes state and plan files, private-key detection runs in pre-commit and CI. Rest Planned (Phases 1, 2) |
| T12 | Denial of service | Unbounded API calls trigger throttling or account limits | Incomplete scans, degraded accounts | Bounded worker pools, rate limiting, retries with backoff and jitter, partial-failure marking | Planned (Phase 1) |
| T13 | Elevation | Remediation damages a production resource | Outage or data loss | Dry-run by default, approval, exemptions, safety constraints, sandbox account first | Planned (Phase 4) |

## 4. Residual risks

These remain even if every planned mitigation is built:

- **Compromised operator workstation or CI runner.** It holds whatever credentials the session has. Short-lived credentials and narrow roles limit the damage but do not remove it.
- **Over-broad human access to the AWS account.** Anyone with administrator rights can change resources or audit storage outside CloudGuard.
- **Schemas prove shape, not truth.** A well-formed inventory can still be wrong.
- **Fakes and real AWS can differ.** Unit tests use fake AWS clients, so they only prove the code handles responses its author anticipated. Integration tests against the real sandbox account cover the gap, but they run by hand rather than in CI until GitHub OIDC arrives in Phase 6.
- **Approval fatigue.** Operators may approve proposals without reading them.
- **No universal rollback.** Some remediations, such as encrypting an existing EBS volume, require replacement and cannot simply be undone.

## 5. Out of scope for the initial release

Multi-tenant isolation, Azure and GCP, a web interface, and defense against a fully compromised AWS organization.

## 6. Review

Review this model at the start of every phase, and whenever a new trust boundary or identity is added.
