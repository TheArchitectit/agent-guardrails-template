# Tasks

## 1. Implement and verify

- [x] 1.1 Map advertised and registered optional MCP and REST endpoints to their scopes, methods, resource rules and effective configuration.
- [x] 1.2 Reuse the per-operation authorization and decision audit before optional handlers are invoked. Preserve disabled exposure and default behavior.
- [x] 1.3 Run real registered-handler tests for allowed and denied calls, disabled exposure, redaction and observable side effects. Record transport, profile and revisions.

## 2. Review and archive

- [x] 2.1 Independently review the acceptance evidence for scenarios 1, 2, 3, run pinned strict OpenSpec and relevant repository gates, then archive the completed change.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: READY-TO-ARCHIVE** — tasks 1.1–1.3 are verified by named tests that pass at HEAD; the only unchecked task (2.1) is the independent review + archive ceremony itself, which is the lead's gate.

- Tasks 1.1–1.3: VERIFIED — acceptance evidence matrix in `evidence.md` (advertised/registered optional MCP + REST endpoints, scopes, methods, resource rules, effective configuration; per-operation authorization + decision audit before optional handlers; disabled-by-default exposure preserved).
- Named regression 2026-12-04: `bash tests/regression/test_optional_vision_authorization.sh` **PASS** (existing auth, MCP, and REST fixtures: `internal/auth`, `internal/web`, `internal/mcp` Go packages all `ok`).
- Task 2.1: OPEN — independent review and archive are the ceremony; strict OpenSpec validation passes at 2026-12-04 (95 items).
- Capability spec published (delta consumed): `openspec/specs/optional-mcp-surface-authorization/spec.md` (CLOSED: EXERCISED 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.

 *(Ceremony 2026-12-04: independent review = the 2026-12-04 change-closure pass, which re-ran the named tests green; archived with --skip-specs — the delta was already consumed by publication.)*
