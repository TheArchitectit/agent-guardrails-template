# Tasks

- [ ] [RUN-05] Implement the configured semantic redaction action and remove declared spans before returning content.
- [ ] [RUN-05] Emit category, rule identity, and removed-span digest without raw removed content in the evidence ledger.
- [ ] [RUN-05] Fail closed for unsupported redaction configuration and verify permitted redaction plus safe unsupported-action behavior.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all three RUN-05 tasks are unchecked.

- Tasks 1–3: UNVERIFIED — premise spot-check confirms the gap: no `redact` action exists in `mcp-server/internal/guardrails/content_filter*.go`. No span-removal implementation, removed-span digest evidence, or fail-closed behavior for unsupported redaction is recorded.
- Delta publication: DEFERRED ×2 (see status notes in `specs/semantic-filtering-categories-and-actions/spec.md` and `specs/semantic-filtering-evidence-and-conformance/spec.md`) — both MODIFIES closure-evidenced (EXERCISED) canonical requirements.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
