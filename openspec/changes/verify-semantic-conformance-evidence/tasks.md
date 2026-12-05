# Tasks

- [ ] [RUN-02] Define and pin representative positive and benign negative fixtures plus a minimum detection-rate bar and maximum false-positive budget for every shipped semantic category.
- [ ] [RUN-02] Evaluate fixtures with the configured classifier and capture category-level measured rates, both thresholds, identities, and fixture-level misses; fail verification when either threshold is unmet.
- [ ] [RUN-02] Label reference-classifier output as harness-only evidence and exclude it from production performance claims.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all three RUN-02 tasks are unchecked.

- Tasks 1–3: UNVERIFIED — no pinned per-category positive/benign-negative fixture sets, no declared detection/false-positive thresholds, no configured-classifier measured rates or fixture-level misses, and no reference-classifier harness-only labeling are recorded in the tree. (The default corpus's marker-recognition limitation named in the proposal is not resolved by any recorded change.)
- Delta publication: DEFERRED (see status note in `specs/semantic-filtering-evidence-and-conformance/spec.md`) — MODIFIES the closure-evidenced (EXERCISED) `per-category conformance corpora` requirement.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
