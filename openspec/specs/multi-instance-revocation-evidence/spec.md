# multi-instance-revocation-evidence Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines reviewable evidence for verifying multi-instance credential revocation as part of an enterprise deployment rollout.

## Requirements

### Requirement: For a rollout with multiple service instances, credential revocation
<!-- id: MULTI-INSTANCE-REVOCATION-EVIDENCE-01 -->
For a rollout with multiple service instances, credential revocation SHALL become effective across the selected replica topology and failover path within the documented propagation bound.

#### Scenario: revocation is tested against only one process
- **WHEN** revocation is tested against only one process
- **THEN** the result is not accepted as evidence for a multi-instance topology.

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/specs/multi-instance-revocation-evidence/spec.md`](../../changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/specs/multi-instance-revocation-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `For a rollout with multiple service instances, credential revocation` | **EXERCISED** | No revocation drill recorded | Pending: approved drill plan + synthetic-credential failover drill with measured bound (tasks 1–3) — the lab-host-4 two-instance drill (2026-12-09): the shared registry + the 15s reload; both instances denied at t+12s (the same tick); the unrelated credential unaffected; the failover path observes the revocation (the archived package's evidence) |
