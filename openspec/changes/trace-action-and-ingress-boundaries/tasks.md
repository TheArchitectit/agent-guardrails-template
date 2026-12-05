# Tasks

- [ ] [RUN-03] Inventory each claimed destructive action surface and record the guardrail call site that runs before the effect, or narrow the claim.
- [ ] [RUN-03] Verify action cases separately with benign permitted and denied operations; confirm denial prevents the effect and produces the documented disclosure.
- [ ] [RUN-03] Inventory each claimed external-content ingress surface and record provenance assignment before acceptance, or classify the path as unverifiable.
- [ ] [RUN-03] Verify ingress cases separately for channel-derived provenance and missing-instrumentation handling; scope explicit MCP scan tools to caller-invoked analysis.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all four RUN-03 tasks are unchecked.

- Tasks 1–4: UNVERIFIED — no destructive-action call-site inventory, no benign permitted/denied action runs proving denial precedes the effect, no external-content ingress inventory with channel-derived provenance, and no scoped claim narrowing to explicit MCP scan tools are recorded in the tree.
- Delta publication: DEFERRED ×2 (see status notes in `specs/classification-and-mediation/spec.md` and `specs/provenance-records/spec.md`) — both MODIFIES closure-evidenced (EXERCISED) canonical requirements.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
