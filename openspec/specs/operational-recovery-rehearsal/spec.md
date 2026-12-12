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

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `OPERATIONAL-RECOVERY-REHEARSAL-01` (A rollout) | **EXERCISED** | `openspec/changes/archive/2026-12-09-ops04-rehearse-operational-recovery/evidence/operational-recovery-2026-12-09.md` | `tests/test_qualification_record_contracts.py` |
