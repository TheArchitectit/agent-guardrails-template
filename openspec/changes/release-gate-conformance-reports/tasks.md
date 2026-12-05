# Tasks

- [ ] [RUN-06] Produce content-addressed, immutable, retained conformance reports bound to source revision, corpus, classifier, policy, release candidate, and relevant runtime versions; verify report digest on retrieval and prevent overwrite for the same identity.
- [ ] [RUN-06] Add a required release gate that checks report freshness, per-category thresholds, false-positive budgets, and artifact completeness.
- [ ] [RUN-06] Block verified promotion for absent, stale, altered, unavailable, incomplete, or failing reports and retain named misses as part of the immutable artifact.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all three RUN-06 tasks are unchecked.

- Tasks 1–3: UNVERIFIED — no content-addressed immutable report artifacts, no required release-gate wiring that checks report freshness/thresholds/completeness, and no promotion-blocking behavior are recorded in the tree.
- Delta publication: DEFERRED ×2 (see status notes in `specs/prompt-injection-evidence-and-conformance/spec.md` and `specs/semantic-filtering-evidence-and-conformance/spec.md`) — the former MODIFIES closure-evidenced requirements and ADDED one; the latter MODIFIES `version-bump invalidation`. Publication belongs to the archive ceremony.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
