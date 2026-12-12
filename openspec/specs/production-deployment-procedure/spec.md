# production-deployment-procedure Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines reviewable evidence for reconciling the production deployment guide as part of an enterprise deployment rollout.

## Requirements

### Requirement: The production deployment procedure
<!-- id: PRODUCTION-DEPLOYMENT-PROCEDURE-01 -->
The production deployment procedure SHALL state the current supported profile, render/preflight, protected secret sourcing, staging, migration, readiness, and rollback sequence and identify superseded paths.

#### Scenario: a documented command or sequence omits a currently required deployment control
- **WHEN** a documented command or sequence omits a currently required deployment control
- **THEN** the guide marks it unsupported for rollout and points operators to the verified sequence.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `PRODUCTION-DEPLOYMENT-PROCEDURE-01` (The production deployment procedure) | **EXERCISED** | `mcp-server/deployment-guide.md` | `tests/test_state_and_guide_contracts.py` |
