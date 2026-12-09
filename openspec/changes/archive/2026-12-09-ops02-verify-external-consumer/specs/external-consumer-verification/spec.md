# Spec Delta

> **Delta status (2026-12-04): PUBLISHED — consumed by publication.** Applied to
> [`openspec/specs/external-consumer-verification/spec.md`](../../../../../specs/external-consumer-verification/spec.md)
> by the change-closure pass. Do not re-apply this delta at archive ceremony.

## Purpose

Defines reviewable evidence for verify the external consumer contract as part of an enterprise deployment rollout.

## ADDED Requirements

### Requirement: Where an external consumer participates, rollout evidence
Where an external consumer participates, rollout evidence SHALL show that the named consumer version verifies signed evidence and enforces the declared identity and policy contract; a receipt or observe-only result SHALL NOT authorize an effect.

#### Scenario: only producer or verifier unit tests are available
- **WHEN** only producer or verifier unit tests are available
- **THEN** consumer acceptance is recorded as unverified and the rollout is not declared ready for that consumer.
