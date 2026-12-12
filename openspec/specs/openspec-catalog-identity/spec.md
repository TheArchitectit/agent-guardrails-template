# openspec-catalog-identity Specification

## Purpose

The OpenSpec catalog gives reviewers a complete, unambiguous view of specification files and their own status evidence.

## Requirements

### Requirement: Catalog lists spec files by unique path
<!-- id: OPENSPEC-CATALOG-IDENTITY-01 -->
The repository catalog SHALL enumerate every OpenSpec specification by full path and preserve distinct requirement sets even when filenames or short slugs overlap.

#### Scenario: Catalog covers all specification paths
- **WHEN** the repository specification inventory is published
- **THEN** each current specification file appears once by full path and overlapping short names remain distinguishable.

### Requirement: Template audit work item identifiers are unique
<!-- id: OPENSPEC-CATALOG-IDENTITY-02 -->
The template audit gap register SHALL assign a unique identifier to each open and archived work item. The integration audit, verification queue, and numbered change path SHALL refer to the same work item when they use that identifier.

#### Scenario: New audit proposals coexist with archived audit work
- **WHEN** an architecture proposal is added to the template audit register
- **THEN** its identifier is distinct from every existing register row, resolves to the same proposal across the integration audit and verification queue, and leaves prior archive identifiers attached to their original evidence.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `OPENSPEC-CATALOG-IDENTITY-01` (Catalog lists spec files by unique path) | **EXERCISED** | `openspec/INDEX.md` | `tests/test_openspec_process_controls.py` |
| `OPENSPEC-CATALOG-IDENTITY-02` (Template audit work item identifiers are unique) | **EXERCISED** | `openspec/audits/2026-11-25-template-gap-register.md` (RECORD-DELIVERABLE: the register IS the product, so the audit classifies it EVIDENCE-ONLY by design) | `tests/test_openspec_process_controls.py` — asserts every register row's identifier is unique (and proves the check reports a synthetic duplicate), that the integration audit and verification queue use only register identifiers, and that every row's archived evidence still resolves at its linked path. The reconciliations this binds are the register's own history: `TPL-55` (`openspec/changes/archive/2026-11-26-tpl55-reconcile-audit-work-item-identifiers/evidence.md`, 56 unique rows after three duplicate `TPL-49`–`TPL-51` ids were corrected) and `INV-01`/`ARC-01`. |
