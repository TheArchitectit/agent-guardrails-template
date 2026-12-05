# production-deployment-procedure Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines reviewable evidence for reconciling the production deployment guide as part of an enterprise deployment rollout.

## Requirements

### Requirement: The production deployment procedure
The production deployment procedure SHALL state the current supported profile, render/preflight, protected secret sourcing, staging, migration, readiness, and rollback sequence and identify superseded paths.

#### Scenario: a documented command or sequence omits a currently required deployment control
- **WHEN** a documented command or sequence omits a currently required deployment control
- **THEN** the guide marks it unsupported for rollout and points operators to the verified sequence.

## Requirement Closure

Published 2026-12-04 from
[`changes/dep02-reconcile-production-guide/specs/production-deployment-procedure/spec.md`](../../changes/dep02-reconcile-production-guide/specs/production-deployment-procedure/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `The production deployment procedure` | **NOT_RUN** | Guide reconciliation not recorded | Pending: command trace, guide update, isolated-staging execution (tasks 1–3) |
