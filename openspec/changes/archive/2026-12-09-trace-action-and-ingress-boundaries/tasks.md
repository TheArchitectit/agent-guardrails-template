# Tasks

- [x] [RUN-03] Inventory each claimed destructive action surface and record the guardrail call site that runs before the effect, or narrow the claim.      **INVENTORIED 2026-12-09**: the five surfaces (Pi edit/write, Pi bash,
      Pi non-bash, the server mutating built-ins — the claim narrowed, the
      explicit MCP analysis tools) with the pre-effect call sites + the
      tpl44 evidence. [evidence/action-ingress-trace-2026-12-09.md](evidence/action-ingress-trace-2026-12-09.md)
- [x] [RUN-03] Verify action cases separately with benign permitted and denied operations; confirm denial prevents the effect and produces the documented disclosure.      **VERIFIED 2026-12-09**: the benign permitted (E2/B1/B3b) + the denied
      (E1/B2/B3/B4) cases — every denial's effect counter zero; the disclosure
      (block reason + violation-log entry). [evidence/action-ingress-trace-2026-12-09.md](evidence/action-ingress-trace-2026-12-09.md)
- [x] [RUN-03] Inventory each claimed external-content ingress surface and record provenance assignment before acceptance, or classify the path as unverifiable.      **INVENTORIED 2026-12-09**: the scan (channel -> provenance verdict +
      hash), the mark (channel + id markers), the check (recorded lookup;
      not-found handling), the injection-defense handler; the uninstrumented
      paths classified unverifiable. [evidence/action-ingress-trace-2026-12-09.md](evidence/action-ingress-trace-2026-12-09.md)
- [x] [RUN-03] Verify ingress cases separately for channel-derived provenance and missing-instrumentation handling; scope explicit MCP scan tools to caller-invoked analysis.      **VERIFIED 2026-12-09 (lab-host-4)**: the file + api channels (source
      recorded per scan); the sanitization (zero-width stripped) + detection;
      the missing-instrumentation handling (unknown id -> not-found); the
      explicit MCP scan tools scoped to caller-invoked analysis. [evidence/action-ingress-trace-2026-12-09.md](evidence/action-ingress-trace-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all four RUN-03 tasks are unchecked.

- Tasks 1–4: UNVERIFIED — no destructive-action call-site inventory, no benign permitted/denied action runs proving denial precedes the effect, no external-content ingress inventory with channel-derived provenance, and no scoped claim narrowing to explicit MCP scan tools are recorded in the tree.
- Delta publication: DEFERRED ×2 (see status notes in `specs/classification-and-mediation/spec.md` and `specs/provenance-records/spec.md`) — both MODIFIES closure-evidenced (EXERCISED) canonical requirements.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
