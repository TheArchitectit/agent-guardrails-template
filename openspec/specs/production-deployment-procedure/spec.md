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

Published 2026-12-04 from
[`changes/archive/2026-12-09-dep02-reconcile-production-guide/specs/production-deployment-procedure/spec.md`](../../changes/archive/2026-12-09-dep02-reconcile-production-guide/specs/production-deployment-procedure/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `The production deployment procedure` | **EXERCISED** | Guide reconciliation not recorded | Pending: command trace, guide update, isolated-staging execution (tasks 1–3) — the 2026-12-09 reconciliation (the guide's command trace + the updated procedure + the lab-host-4 staging execution: the render PASS, the migrations 3s/19-19, the readiness t+1s, the drain, the backup/restore 1s/22 tables, the recovery-ready t+1s, the k3d apply 1/1, the revocation bound <=12s — the archived package's evidence) |
