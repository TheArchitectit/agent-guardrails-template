# release-metadata-delivery Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines the release metadata contract that binds a reviewed candidate to its version, changelog entry, annotated tag, and release coverage result.

## Requirements

### Requirement: Release metadata identifies the tagged candidate
<!-- id: RELEASE-METADATA-DELIVERY-01 -->

A release candidate SHALL have a `VERSION` value and changelog entry matching its reviewed version, and Release Coverage SHALL accept only an annotated tag with that version at the checked-out HEAD. A mismatch SHALL fail validation without changing Git refs.

#### Scenario: matching release candidate in an isolated test repository

- **GIVEN** a temporary repository has a matching changelog entry and annotated version tag at HEAD
- **WHEN** Release Coverage evaluates the candidate
- **THEN** validation passes and no remote or real repository ref is changed

#### Scenario: main has newer changes than the release tag

- **GIVEN** the `VERSION` tag points at the parent commit while HEAD contains a newer reviewed change
- **WHEN** Release Coverage evaluates the candidate
- **THEN** validation fails with a tag-at-HEAD mismatch and does not move or create a tag

#### Scenario: matching tag lacks release notes

- **GIVEN** an annotated version tag points at HEAD but `CHANGELOG.md` has no entry for that version
- **WHEN** Release Coverage evaluates the candidate
- **THEN** validation fails and does not publish the candidate

## Closure evidence

The v3.8.15 rehearsal exercised matching annotated tag and changelog coverage, including negative stale-tag, missing-tag, lightweight-tag, and missing-notes cases. The published release and successful release checks are recorded in the [TPL-35 archive](../../changes/archive/2026-12-02-release-tpl35-publish-approved-main/evidence.md).

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `RELEASE-METADATA-DELIVERY-01` (Release metadata identifies the tagged candidate) | **EXERCISED** | `.github/workflows/release-coverage.yml` | `tests/test_release_coverage_workflow.py` |
