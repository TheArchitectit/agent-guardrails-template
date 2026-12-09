# Semantic Filtering Evidence and Conformance

> **Delta status (2026-12-04): PUBLICATION DEFERRED — not consumed.** This delta
> modifies requirements in the existing canonical spec
> [`openspec/specs/semantic-filtering-evidence-and-conformance/spec.md`](../../../../../specs/semantic-filtering-evidence-and-conformance/spec.md).
> The canonical requirement text it modifies is closure-evidenced (EXERCISED rows), so
> applying this draft now would replace verified text with unverified text and invalidate
> the closure table.
> The delta stays the authoritative draft; publication belongs to the archive ceremony
> after the originating change is accepted.

## MODIFIED Requirements

### Requirement: version-bump invalidation

Incrementing a classifier or model version SHALL invalidate prior claims for affected categories until conformance runs against the new version. Release promotion SHALL require a current passing report bound to the classifier/model, bundle policy, corpus versions, and candidate. Missing, stale, or failing reports SHALL block verified promotion.

#### Scenario: model upgraded without corpus run

- **GIVEN** a bundle updates a classifier version
- **WHEN** the bundle is evaluated for release without a matching conformance report for the new version
- **THEN** the gate flags category claims as stale and blocks verified promotion
