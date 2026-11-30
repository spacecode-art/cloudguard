# ADR-005: Real AWS for integration testing

- Status: Accepted
- Date: 2026-11-30

## Context

CloudGuard reads and, later, modifies AWS resources. The blueprint suggested a local emulator where supported, plus an isolated real sandbox account for real integration testing. The Atlas plan this project borrows from moved from LocalStack to MiniStack after LocalStack paywalled state persistence, which is a reminder that emulator tooling changes quickly.

## Problem

How should collectors, the remediation adapters and the end-to-end test be exercised, given that unit tests alone only prove the code handles responses its author imagined?

## Decision

Use two test layers and no emulator.

1. **Unit tests with fake AWS clients.** The AWS-facing code sits behind small interfaces, and tests inject fakes. These run everywhere, including CI on every pull request, and need no AWS credentials.
2. **Integration tests against a dedicated real AWS sandbox account.** They live behind the Go build tag `integration`, run by hand from the owner's machine, and use short-lived SSO credentials.

CI holds no AWS credentials until Phase 6, when GitHub OIDC replaces any stored secret. Real test resources are created for a run and destroyed afterward. A budget alert exists before the first resource is created. The setup is described in `docs/operations/aws-sandbox-setup.md`.

## Alternatives considered

1. **Emulator only (LocalStack, MiniStack or similar).** Free and runnable in CI. Rejected because the main risks here are behaviours an emulator may not reproduce: public-access-block semantics, IAM policy evaluation, throttling and pagination limits. For a tool that changes security settings, passing against an imitation is weak evidence. It also adds a tool whose licensing and behaviour have already changed once in this ecosystem.
2. **Emulator for CI plus real AWS for validation.** The most complete option, but a third layer to maintain, and two sets of results that can disagree.
3. **Real AWS only, no fakes.** Rejected: slow, costly, and CI could not run without credentials.

## Consequences

- Positive: results reflect real AWS behaviour, and the project can state plainly that it was run against a real account.
- Positive: CI stays credential-free and fast.
- Negative: a contributor needs their own AWS account to run integration tests.
- Negative: real accounts cost money and carry risk. The testbed contains deliberately insecure resources, so a mistake could expose something to the internet. Mitigations are an empty bucket, a random name, no real data, immediate destruction, and a budget alert.
- Negative: real tests are slower and can be affected by eventual consistency, so they need retries and careful cleanup.
- Supersedes the README statement that integration tests use a local emulator. No earlier ADR is superseded.
