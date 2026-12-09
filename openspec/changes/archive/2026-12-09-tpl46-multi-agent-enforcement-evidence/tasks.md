# Tasks

## 1. Exercise the integrated multi-agent request path

- [x] 1.1 Start an isolated MCP server through its production startup constructor with a temporary, digest-recorded safety-chain configuration.
- [x] 1.2 Invoke the registered agent-validation tool and verify the configured chain replaces defaults, ordered validators run, and results bind to the request/config revision.
- [x] 1.3 Exercise validator unavailable/error paths and all supported conflict strategies; verify outcomes and audit evidence are consistent with actual behavior.
- [x] 1.4 Test unsupported `agent_registry`/`cross_agent_policies` YAML and unavailable LLM validator behavior; record these as refused/not implemented, not coverage.
      **RECORDED 2026-12-09**: the strict loader (KnownFields) refused both
      keys -> the server refused to start (the error names the type); recorded
      as refused/not implemented, not coverage. The unavailable LLM validator:
      the content_filter step's unavailable report. [evidence/multi-agent-enforcement-2026-12-09.md](evidence/multi-agent-enforcement-2026-12-09.md)
- [x] 1.5 Produce redacted evidence with request/config IDs, validator/strategy, and output digests but no synthetic payload text or credentials.

## 2. Review coverage boundaries

- [x] 2.1 Independently trace the tool from registry through dispatch to the real registry/chain and result.
- [x] 2.2 Confirm claims are limited to supported MCP paths and do not imply generic host or Pi integration.

## Workflow follow-up

Do not treat unit/loader tests or a built registry alone as runtime proof. Keep all tasks open until the integrated request path and reviewer checks pass.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.2 are all unchecked.

- Tasks 1.1–2.2: NOT_RUN — no integrated run through the production MCP startup constructor and registered agent-validation tool, no conflict-strategy or fail-closed unavailability evidence, and no independent registry-to-dispatch trace. Per the workflow follow-up, unit/loader tests or a built registry alone must not be treated as runtime proof.
- Capability spec published (delta consumed): `openspec/specs/multi-agent-runtime-enforcement/spec.md` (OPEN: NOT_RUN 2).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
