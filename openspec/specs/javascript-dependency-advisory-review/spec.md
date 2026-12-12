# javascript-dependency-advisory-review Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines dated advisory review evidence for JavaScript extension dependency trees, distinguishing runtime dependencies from development tooling.

## Requirements

### Requirement: Dependency advisory results are dated and scoped
<!-- id: JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-01 -->

Maintainers SHALL record JavaScript advisory results with scan date, lockfile identity, and runtime versus development dependency scope.

#### Scenario: review extension dependency findings

- **WHEN** a maintainer reviews an extension dependency audit
- **THEN** the record identifies the scanned lockfile and date and reports runtime and development results separately without asserting reachability from counts alone

### Requirement: Advisory results receive an explicit disposition
<!-- id: JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-02 -->

Maintainers SHALL record a disposition for each dated advisory review before using it as release evidence.

#### Scenario: use an audit as release evidence

- **WHEN** a release review cites a JavaScript dependency audit
- **THEN** the cited record includes a maintainer disposition and its scan context

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-01` (Dependency advisory results are dated and scoped) | **EXERCISED** | `openspec/changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-12-09/audit-dispositions.md`, `openspec/changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-11-25/audit.md` | `tests/test_ci_and_advisory_contracts.py` |
| `JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-02` (Advisory results receive an explicit disposition) | **EXERCISED** | `openspec/changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-12-09/audit-dispositions.md` | `tests/test_ci_and_advisory_contracts.py` |
