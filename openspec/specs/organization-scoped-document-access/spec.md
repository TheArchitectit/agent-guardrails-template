# organization-scoped-document-access Specification

Status: OPEN (NOT_RUN 1)

## Purpose

The generic document store supports ID, slug, category and full-text paths. Those paths do not establish the current source permission and trusted organization isolation required for a shared document service.

## Requirements

### Requirement: Shared document access follows trusted organization and source authority
<!-- id: ORGANIZATION-SCOPED-DOCUMENT-ACCESS-01 -->
Shared document surfaces SHALL enforce trusted organization isolation and current source permissions across every supported lookup, listing, search, write and cache path. A profile that delegates retrieval SHALL identify its external enforcement owner.

#### Scenario: Permitted shared retrieval
- **WHEN** a validated caller has source permission within the trusted organization
- **THEN** only permitted content and bounded metadata are returned

#### Scenario: Cross-organization or withdrawn authority
- **WHEN** another organization reuses a logical identifier or a source grant is withdrawn
- **THEN** lookups, search results and cached reads disclose no record outside the caller's current permission

#### Scenario: External retrieval profile
- **WHEN** an adopting profile delegates permission-sensitive retrieval
- **THEN** the profile exposes only the approved repository-owned surfaces and records the external enforcement owner

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/specs/organization-scoped-document-access/spec.md`](../../changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/specs/organization-scoped-document-access/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Shared document access follows trusted organization and source authority` | **NOT_RUN** | Document surfaces inventoried ([evidence.md](../../changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/evidence.md)); approved permission authority and access profile still unselected | Pending: task 1.1–1.3 (permission-source selection, boundary enforcement, paired-identity tests). Clears with: a selected permission source and access profile, boundary enforcement on every lookup/listing/search/write/cache path, and paired-identity tests that prove cross-organization disclosure is refused. Owner: Platform auth/operations (`OPS-03`); the orphaned `tpl-54` register row records no owner, which is itself an owner decision. |
