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

Published 2026-12-04 from
[`changes/archive/2026-12-09-audit-javascript-dev-dependencies/specs/javascript-dependency-advisory-review/spec.md`](../../changes/archive/2026-12-09-audit-javascript-dev-dependencies/specs/javascript-dependency-advisory-review/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Dependency advisory results are dated and scoped` | **EXERCISED** | `scripts/audit-javascript-dev-dependencies.mjs`; dated records in [evidence/2026-11-25](../../changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-11-25/audit.md) and [evidence/2026-11-27](../../changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-11-27/audit.md) (baseline `ec06a4c`, Node 22.20.0 / npm 10.9.3) | `bash tests/regression/test_vscode_packaging_dependency_audit.sh` re-run 2026-12-04: `--omit=dev` tree 0 vulnerabilities; full tree 11 advisories (1 low, 9 moderate, 1 critical) — the recorded runtime/dev split reproduces |
| `Advisory results receive an explicit disposition` | **EXERCISED** | `evidence/2026-12-09/audit-dispositions.md` — all 12 reported entries dispositioned; the runtime-only audits prove 0 runtime entries on both packages (2026-12-09 pass) | Task 1.2 unchecked. The named gate exits 1 while dev-tree advisories persist; dispositions required before the records are release evidence |
