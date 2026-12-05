# Tasks

## 1. Evidence and implementation

- [ ] 1. Agree the selected pilot and inventory schema with service, control, and operations owners; keep identities and environment details in the approved private system.
- [ ] 2. Populate and approve the pilot inventory, recording revision/date and a redacted stable reference; verify all required fields and owners are present.
- [ ] 3. Review the evidence record for sensitive data and confirm readiness status remains blocked for missing or unapproved entries.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked; the approved inventory intentionally lives outside the tree.

- Tasks 1–3: UNVERIFIED — no owner-agreed schema, approved pilot inventory revision/date, or redacted readiness reference is recorded in the package. Readiness must remain blocked for missing or unapproved entries until that private record exists.
- Capability spec published (delta consumed): `openspec/specs/rollout-inventory-and-ownership/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
