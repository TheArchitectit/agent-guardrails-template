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

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `MULTI-INSTANCE-REVOCATION-EVIDENCE-01` (For a rollout with multiple service instances, credential revocation) | **EXERCISED** | `openspec/changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/evidence/multi-instance-revocation-2026-12-09.md` | `tests/test_qualification_record_contracts.py` |
