# Tasks

- [ ] [RUN-01] Add supported-runtime capability checks with a benign permitted operation that succeeds and a benign denied operation that is blocked for each claimed boundary.
- [ ] [RUN-01] Record runtime identity, version, host profile, configured isolation level, operation, and observed result; distinguish static plan checks.
- [ ] [RUN-01] Modify `isolation in evidence` so signed workload envelopes include declared/actual isolation, enforcing runtime identity/version, measured host capability, and whether containment held through workload completion.
- [ ] [RUN-01] Add hermetic verifier tests with a local generated verification key: verify signed field binding offline, reject omitted or altered fields, and ensure interruption/fault evidence cannot claim successful completion.
- [ ] [RUN-01] Reconcile the sandbox closure evidence to distinguish safe capability checks, signed run-specific evidence, and full escape-fixture conformance; do not retain an exercised claim based only on static helper tests.
- [ ] [RUN-01] Mark only the safe capability checks exercised; leave escape-fixture conformance and unevaluated profiles explicitly unverified.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all six RUN-01 tasks are unchecked.

- Tasks 1–6: UNVERIFIED — no supported-runtime capability checks (benign permitted/denied), no signed workload envelope records, no hermetic verifier tests with a generated verification key, and no sandbox closure reconciliation are recorded. Tasks 5–6 (reconciling `openspec/specs/sandbox-conformance-and-evidence/spec.md` closure rows to distinguish safe capability checks from escape-fixture conformance) are themselves open work and are deliberately not done by this pass.
- Delta publication: DEFERRED (see status note in `specs/sandbox-conformance-and-evidence/spec.md`) — MODIFIES two closure-evidenced (EXERCISED) requirements and ADDED one; publication belongs to the archive ceremony together with the closure reconciliation.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
