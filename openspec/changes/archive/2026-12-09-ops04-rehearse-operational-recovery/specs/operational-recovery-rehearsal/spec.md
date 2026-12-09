# Spec Delta

> **Delta status (2026-12-04): PUBLISHED — consumed by publication.** Applied to
> [`openspec/specs/operational-recovery-rehearsal/spec.md`](../../../../../specs/operational-recovery-rehearsal/spec.md)
> by the change-closure pass. Do not re-apply this delta at archive ceremony.

## Purpose

Defines reviewable evidence for rehearse operational recovery as part of an enterprise deployment rollout.

## ADDED Requirements

### Requirement: A rollout
A rollout SHALL have an operator-reviewed rehearsal of migrations, readiness, backup/restore, and recovery or rollback for its selected topology, with objectives and observed outcomes recorded.

#### Scenario: rollback or restore exists only as design or unit-test evidence
- **WHEN** rollback or restore exists only as design or unit-test evidence
- **THEN** operational recovery remains unverified and readiness stays pending.
