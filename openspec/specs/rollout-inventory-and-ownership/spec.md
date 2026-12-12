# rollout-inventory-and-ownership Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines reviewable evidence for the approved rollout inventory and ownership record as part of an enterprise deployment rollout.

## Requirements

### Requirement: A rollout
<!-- id: ROLLOUT-INVENTORY-AND-OWNERSHIP-01 -->
A rollout SHALL have an approved inventory of consumers, topology, supported profile, data/network boundaries, applicable controls, and accountable service, control, and operations owners before it is described as ready.

#### Scenario: a consumer, profile, boundary, applicable control, or accountable owner is missing from the approved inventory
- **WHEN** a consumer, profile, boundary, applicable control, or accountable owner is missing from the approved inventory
- **THEN** the readiness record remains incomplete and cannot be marked ready.

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-ops01-approve-rollout-inventory/specs/rollout-inventory-and-ownership/spec.md`](../../changes/archive/2026-12-09-ops01-approve-rollout-inventory/specs/rollout-inventory-and-ownership/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `A rollout` | **NOT_RUN** | No approved inventory recorded | Pending: owner-agreed schema and approved pilot inventory in the private system (tasks 1–3); repo carries redacted references only. Clears with: an approved inventory naming consumers, topology, supported profile, data/network boundaries, applicable controls and the accountable service/control/operations owners. Owner: Platform operations (`OPS-01`); the inventory itself lives with the rollout owner, never in this repo. |
