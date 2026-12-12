# operational-recovery-rehearsal Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines reviewable evidence for rehearsing operational recovery as part of an enterprise deployment rollout.

## Requirements

### Requirement: A rollout
<!-- id: OPERATIONAL-RECOVERY-REHEARSAL-01 -->
A rollout SHALL have an operator-reviewed rehearsal of migrations, readiness, backup/restore, and recovery or rollback for its selected topology, with objectives and observed outcomes recorded.

#### Scenario: rollback or restore exists only as design or unit-test evidence
- **WHEN** rollback or restore exists only as design or unit-test evidence
- **THEN** operational recovery remains unverified and readiness stays pending.

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-ops04-rehearse-operational-recovery/specs/operational-recovery-rehearsal/spec.md`](../../changes/archive/2026-12-09-ops04-rehearse-operational-recovery/specs/operational-recovery-rehearsal/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `A rollout` | **EXERCISED** | No rehearsal recorded | Pending: isolated-staging rehearsal with measured objectives (tasks 1–3) — the lab-host-4 rehearsal (2026-12-09): ordered migrations 001-019 (3s, 19/19); readiness t+1s; drain graceful (SIGTERM -> stopped gracefully); backup (55674 bytes) -> wipe -> restore (1s) -> integrity (19/19 + 22 tables) -> recovery-ready t+1s (the archived package's evidence) |
