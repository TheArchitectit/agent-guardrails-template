# Tasks

- [ ] [TPL-36] Define evidence fields that identify the selected assembly, MCP build digest, policy digest, runtime profile, and checks.
- [ ] [TPL-36] Bind the runtime-observed MCP build and policy digest to the selected assembly and reject mismatches or missing identities.
- [ ] [TPL-36] Verify exact match and controlled mismatch outcomes using authorized fixtures and retain the results.
- [ ] [TPL-36] Confirm the evidence change preserves Spec 08's runtime contract and remains separate from external-consumer transport acceptance.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all four TPL-36 tasks are unchecked and no implementation or fixture evidence exists in the tree.

- Tasks 1–4: UNVERIFIED — no assembly identity fields, runtime binding check, or matching/mismatch fixture results found; nothing in the tree contradicts or confirms the design beyond `design.md`.
- Capability spec published (delta consumed): `openspec/specs/assembly-runtime-evidence/spec.md` (OPEN: NOT_RUN 2).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
