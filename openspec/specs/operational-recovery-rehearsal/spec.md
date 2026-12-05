# operational-recovery-rehearsal Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines reviewable evidence for rehearsing operational recovery as part of an enterprise deployment rollout.

## Requirements

### Requirement: A rollout
A rollout SHALL have an operator-reviewed rehearsal of migrations, readiness, backup/restore, and recovery or rollback for its selected topology, with objectives and observed outcomes recorded.

#### Scenario: rollback or restore exists only as design or unit-test evidence
- **WHEN** rollback or restore exists only as design or unit-test evidence
- **THEN** operational recovery remains unverified and readiness stays pending.

## Requirement Closure

Published 2026-12-04 from
[`changes/ops04-rehearse-operational-recovery/specs/operational-recovery-rehearsal/spec.md`](../../changes/ops04-rehearse-operational-recovery/specs/operational-recovery-rehearsal/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `A rollout` | **NOT_RUN** | No rehearsal recorded | Pending: isolated-staging rehearsal with measured objectives (tasks 1–3) |
