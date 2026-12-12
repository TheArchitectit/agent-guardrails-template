# External Consumer Verification Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines reviewable evidence for verifying the external consumer contract as part of an enterprise deployment rollout.

## Requirements

### Requirement: Where an external consumer participates, rollout evidence
<!-- id: EXTERNAL-CONSUMER-VERIFICATION-01 -->
Where an external consumer participates, rollout evidence SHALL show that the named consumer version verifies signed evidence and enforces the declared identity and policy contract; a receipt or observe-only result SHALL NOT authorize an effect.

#### Scenario: only producer or verifier unit tests are available
- **WHEN** only producer or verifier unit tests are available
- **THEN** consumer acceptance is recorded as unverified and the rollout is not declared ready for that consumer.

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-ops02-verify-external-consumer/specs/external-consumer-verification/spec.md`](../../changes/archive/2026-12-09-ops02-verify-external-consumer/specs/external-consumer-verification/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Where an external consumer participates, rollout evidence` | **NOT_RUN** | No consumer acceptance run recorded | Pending: named pilot consumer decision and isolated end-to-end run (tasks 1–3). Clears with: a named pilot consumer, its exact version, and an isolated end-to-end run showing it verifies signed evidence and enforces the identity/policy contract. Owner: Consumer integration owners (`OPS-02`). |
