# Tasks

## 1. Implement and verify

- [ ] 1.1 Inventory every shared document entry point, including lookup, listing, search, cache, ingestion and mutable state. Select an approved permission source and supported access profile.
- [ ] 1.2 Implement or enforce the profile-scope boundaries around the document surfaces to be adopted. Record the external retrieval interface and ownership.
- [ ] 1.3 Run paired-identity tests for lookup, search ranking, metadata, cache, denies, revocation and retirement. Record the supported scope and a bounded audit receipt.

## 2. Review and archive

- [ ] 2.1 Independently review the acceptance evidence for scenarios 1, 2, 3, run pinned strict OpenSpec and relevant repository gates, then archive the completed change.

The [document source inventory](evidence.md) records the current routes and storage boundaries. Selection of approved permission authority and profile remains open.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.1 are all unchecked; the permission authority decision is still open.

- Tasks 1.1–2.1: NOT_RUN — `evidence.md` inventories document routes/storage boundaries, but the approved permission source and access profile are unselected (as its own note states); no boundary enforcement or paired-identity test results are recorded.
- Capability spec published (delta consumed): `openspec/specs/organization-scoped-document-access/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
