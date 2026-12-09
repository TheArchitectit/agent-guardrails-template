# Business readiness qualification plan

**Status:** producer assessment drafted at `a445b55715f5ca5d90ea8b3100bf832c048fe000`; independent review and acceptance cases remain open. This plan supports one selected adopter profile and does not claim general production readiness.

## Sprint sequence

| Sprint | Dependency | Writer / evidence collector | Exit tests and receipt | Handoff |
| --- | --- | --- | --- | --- |
| S0 — Select profile | Named business sponsor and chosen product use | Business owner with security, privacy, data, platform, release, and service owners | Written use case, deployment, supported client routes, data classes, required controls, decision owners, recovery/support expectations. Missing roles or criteria remain `NOT_RUN`. | Sponsor → platform/runtime/CI owners and readiness lead. |
| S1 — Qualify security and request paths | S0; selected test identity and synthetic inputs | Runtime, IAM, policy, client owners using `active-runtime-evidence.md` | Exercise named real handlers/host hooks for allow, deny, unavailable, stale/invalid identity, effect suppression, data redaction, and policy activation; bind tests to source/config/policy SHA. | Producer → distinct AppSec/QA reviewer with case inputs, expected outcomes, and receipts. |
| S2 — Qualify one deployment profile | S0 and S1; isolated staging and synthetic secrets | Platform, release, DBA, and SRE owners using DEP-01/02 and OPS-04 | Deterministic render/preflight, unsafe config rejected before apply, migration and readiness checks, backup/restore or rollback, measured RTO/RPO against owner-approved targets. | Staging operator → independent infrastructure/security/QA witness. |
| S3 — Qualify adopter CI/client boundary | S1; an adopter repository and selected client | CI and integration owner; use the existing CI environment/MCP-client qualification as a dependency | Check set binds the exact source/image; failure and missing check block; each declared client/runtime surface has a contract test; fork/private-runner limitations are explicit. | Producer → independent CI witness; adopter admin provides protected-branch acceptance. |
| S4 — Business acceptance | Accepted S1–S3 evidence for the named profile | Business, legal/privacy, security, data, platform, and service owners | Each owner signs its bounded decision; receipt list includes revision, profile, control result, evidence class, and limitations. Current CI must be reconciled, including Release Coverage. | Independent auditor gives per-claim verdict → lead reconciles → accountable business owner signs scope. |

## Evidence rehearsal for this planning change

The readiness contract is exercised as a document record, not a new product
feature. The writer prepares the following cases in the change's acceptance
record; the independent reviewer replays them from the pinned report and
source receipts:

1. **Positive:** all required controls are current, each is bound to the
   declared environment and class, and owner receipts exist. Expected: only
   that selected profile may be labeled accepted.
2. **Negative:** omit the environment owner, use only an upstream CI pass,
   substitute a stale artifact digest, mark a required control skipped, and
   cite an advisory-only client. Expected: each record remains `NOT_RUN` or
   `UNPROVEN`, identifies the dependency, and blocks acceptance.

The reviewer records case input, source SHA, relevant receipt, expected and
observed disposition, and verdict in `openspec/changes/archive/2026-12-09-assess-business-readiness/acceptance-record.md`.
If an executable validator is proposed later, create a separate implementation
change; it is outside this documentation qualification.

## Roles and limits

- **Producer writer:** maintains the report and identifies exact source and
  downstream package links; does not audit their own claims.
- **CI qualification witness:** the separate `guardrails-ci-qualification`
  owner supplies their own run evidence and witness verdict. This plan does not
  change or duplicate that owner's package.
- **Independent auditor:** inspects this report and its evidence first-hand,
  replays the positive/negative record cases, checks source links and OpenSpec
  deltas, and reports PASS/FAIL/NOT_RUN per criterion.
- **Lead:** reconciles the review, reruns native checks, and approves only a
  bounded exact-scope statement.
- **Adopter owners:** retain identity, data, runtime, release, recovery,
  compliance, support, legal, and production-acceptance decisions.

An unavailable owner, host, evidence artifact, or customer system stays
`NOT_RUN`. No deployment, release, external audit, or compliance representation
is part of this plan.

## Commands to run at review/implementation time

```sh
npx openspec validate assess-business-readiness --strict
npx openspec validate --all --strict
python3 -m pytest tests/ -q
```

The final two commands are not run by this planning authoring pass. The repo's
authoritative workstream commands and environment prerequisites remain in the
linked [active sprint plans](README.md).
