# multi-instance-revocation-evidence Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines reviewable evidence for verifying multi-instance credential revocation as part of an enterprise deployment rollout.

## Requirements

### Requirement: For a rollout with multiple service instances, credential revocation
For a rollout with multiple service instances, credential revocation SHALL become effective across the selected replica topology and failover path within the documented propagation bound.

#### Scenario: revocation is tested against only one process
- **WHEN** revocation is tested against only one process
- **THEN** the result is not accepted as evidence for a multi-instance topology.

## Requirement Closure

Published 2026-12-04 from
[`changes/ops03-verify-multi-instance-revocation/specs/multi-instance-revocation-evidence/spec.md`](../../changes/ops03-verify-multi-instance-revocation/specs/multi-instance-revocation-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `For a rollout with multiple service instances, credential revocation` | **NOT_RUN** | No revocation drill recorded | Pending: approved drill plan + synthetic-credential failover drill with measured bound (tasks 1–3) |
