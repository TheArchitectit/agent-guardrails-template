# Tasks

- [ ] [RUN-04] Bind injection envelopes to the active policy digest, classifier identity/version, category, outcome, and subject.
- [ ] [RUN-04] Represent signature presence and verification explicitly; prevent unsigned evidence from being described as sealed.
- [ ] [RUN-04] Verify offline signed evidence and report incomplete legacy records without treating missing fields as verified.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all three RUN-04 tasks are unchecked.

- Tasks 1–3: UNVERIFIED — `mcp-server/internal/evidence/` (`evidence.go`, `sign_bytes.go`, `verify.go`) exists, but no implementation record binds the active policy digest, classifier identity/version, category, outcome, and subject into the envelope or gates sealed-evidence claims on signature state.
- Delta publication: DEFERRED (see status note in `specs/prompt-injection-evidence-and-conformance/spec.md`) — it MODIFIES the closure-evidenced `per-decision evidence` requirement of `openspec/specs/prompt-injection-evidence-and-conformance/spec.md`; applying an unverified draft would replace EXERCISED text.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
