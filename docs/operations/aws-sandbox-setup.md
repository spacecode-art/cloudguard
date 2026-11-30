# AWS sandbox setup

This is the one-time setup for the real AWS account CloudGuard is tested against (see [ADR-005](../adr/0005-real-aws-integration-testing.md)).

> **Verification note:** AWS console screens and free-plan terms change. The steps below describe the intent of each one and the names AWS has used. Where a screen differs from this text, follow the current AWS documentation and record the difference.

## Ground rules

- The account is a **dedicated sandbox**. It holds nothing you care about, and it is never used for other work.
- **Never commit** credentials, access keys, SSO tokens, or real account IDs. Fixtures use the fake account `123456789012`.
- **Never paste** credentials or session output into a chat or an issue.
- Anything deliberately insecure in the testbed is empty, randomly named, short-lived, and destroyed after each test.

## 1. Create the account

1. Create a new AWS account with an email address that is only used for this account.
2. Add billing details. Check in the Billing console which plan or credits the account has, and note it here once known.

## 2. Secure the root user

1. Enable multi-factor authentication on the root user.
2. Do **not** create root access keys.
3. Store the root password in a password manager. The root user is used for account-level setup only, and not for daily work.

## 3. Set a budget alert before creating anything

In the Billing console, create a cost budget with an email alert at a small threshold you choose. A budget **alerts**, it does not stop spending. A forgotten resource still bills until it is deleted.

## 4. Human access through IAM Identity Center

Short-lived credentials replace long-lived access keys.

1. Enable IAM Identity Center. Its home region is chosen at enablement and is awkward to change, so pick it deliberately.
2. Create one user for yourself, with MFA.
3. Create two permission sets: one for **administration** (used only inside this sandbox, to run Terraform), and one **read-only** set.
4. Assign your user to the account with both permission sets.

The administrator set is acceptable here only because the account is a dedicated sandbox. CloudGuard itself does not run as an administrator: Phase 1 creates a read-only Scanner role that the tool assumes, and Phase 4 adds a separate Remediator role.

## 5. Configure the CLI

```bash
aws --version
aws configure sso
aws sso login --profile cloudguard-sandbox
```

- `aws --version` should report version 2. If the command is missing, or reports version 1, install version 2 from the AWS documentation.
- `aws configure sso` prompts for a session name, the start URL, the SSO region and a role. Name the profile `cloudguard-sandbox`.
- The credentials AWS caches live under `~/.aws/`, outside this repository.

## 6. Verify

```bash
aws sts get-caller-identity --profile cloudguard-sandbox
```

A successful call prints an account ID, a user ID and an ARN. That proves the profile works. Do not paste this output anywhere public.

For a shell session:

```bash
export AWS_PROFILE=cloudguard-sandbox
export AWS_REGION=<your chosen region>
```

## Choosing a region

Choose one region and stay in it. IAM is global, so IAM resources show up regardless of region. Opt-in regions must be enabled before use and can have fewer services, so check availability before choosing one.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `The SSO session associated with this profile has expired` | Run `aws sso login --profile cloudguard-sandbox` again |
| `Unable to locate credentials` | The profile is not selected. Set `AWS_PROFILE` or pass `--profile` |
| `AccessDenied` on a read call | The role you signed in with lacks that permission |
| A call works in one region and not another | The resource or service is regional. Check `AWS_REGION` |

## Cleaning up

Destroy test resources after each run with `terraform destroy`, and keep the confirmation output. Check the console for leftovers after each session, because a budget alert only tells you after the fact.
