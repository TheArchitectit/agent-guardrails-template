# TPL-44 — Pi consumer runtime evidence (2026-12-09)

**Requirement ids:** `tpl-44-pi-mediation`, `tpl-44-pi-output`

**Executed:** 2026-12-09 (the lead, direct) · **Fixture:**
`pi-extension/tests/tpl44-consumer-runtime.test.ts` (10 tests) — **the full
pi-extension suite: 210 passed, 0 failed**.

## 1.1 — the synthetic host lifecycle fixture

The fixture calls the **production registration**:
`piGuardrailsExtension(pi)` — the same `pi.on(...)` registrations the Pi
install uses (index.ts:598–605) — against a synthetic host
(`on`/`registerCommand`/`registerTool`), then dispatches events through the
registered handlers. **Effect counters**: the host executes a file edit or a
shell call only when the dispatch does not block — a denial precedes the
effect by construction.

Isolation (the workflow follow-up — no user Pi installation altered):
`HOME` points at a temp dir before the extension modules load;
EXTENSION_DIR (`~/.pi/agent/extensions/pi-guardrails` — the config,
violation log, allow-list, sessions) lands under the temp HOME. The Pi peer
deps (`@earendil-works/pi-tui` — optional peers the host provides) resolve
through the vitest alias stub (`tests/peers/pi-tui-stub.ts` — the TUI
panel's two value imports).

Registration assertion: the eight production handlers across the four events
(session_start ×1, session_shutdown ×1, tool_result ×2, tool_call ×4) + the
registered tools.

## 1.2 — the scenario matrix

| ID | Scenario | Observed | Effect |
|---|---|---|---|
| E1 | edit of a never-read file | **blocked** — the read-before-edit Four Laws rule (law `read-before-edit`, critical) | 0 |
| E2 | read tracked, then edit | **allowed** — the production read-tracking handler records the read | 1 |
| B1 | `ls -la` (read-only) | **allowed** — the classifier's read_only category | 1 |
| B2 | `rm -rf /` + failed typeback | **blocked** — "Catastrophic command confirmation failed" (the typeback typed the wrong text) | 0 |
| B3b | `rm -rf build/` (destructive, not catastrophic) | **allowed** — the scope prompt (`SCOPE_OPTIONS`) → "Allow once" | 1 |
| B3 | ask-level edit | **blocked** — `checkTool`'s ask returns allowed=false + needsConfirmation=true; the permission handler denies with the confirmation reason (the interactive prompt path is the bash handler's scope prompt — the observed production behavior, recorded as-is) | 0 |
| B4 | blocked-level edit | **blocked** — the permission policy (law `halt-when-uncertain`) | 0 |
| — | classifier (direct) | `ls -la`/`git status` → read_only; `rm -rf /` → destructive; `shouldBlock(result).block` → true | — |

**Decision order + denials-before-effects**: every denial scenario's effect
counter stays zero (the counter increments only on an unblocked dispatch).

**Classifier unavailable**: the MCP classifier path (`mcpClient`) is
disconnected in the fixture (no backend) — the local rule classifier
(`bash-classify.ts`) carries the pass/block decisions; the unavailable MCP
path is the recorded degraded mode (the handlers run on local classification).

## 1.3 — the output-validation lifecycle (secret fixture)

O1: a synthetic AWS-style secret pair through the `tool_result` event →
`validateOutput` detects the sensitive data → the violation log carries
`verify-before-commit` (critical) + the status-bar warning — and the
**content comparison: the returned content is unchanged** (the handler
detects + logs; it does not mutate the output). **Classification:
warning-only at the Pi consumer layer** — the redaction enforcement lives at
the Go content-filter layer (the RUN-05 boundary), not in the Pi handler.

The fixture's secret payload is the canonical AWS **example** key pair
(`AKIAIOSFODNN7EXAMPLE` — the documented example, not a real credential);
no fixture payloads are stored in the record.

## 1.4 — the record

| Item | Value |
|---|---|
| Extension revision | agent-guardrails-template `f40de94` (pi-extension 0.2.0) |
| Config | the DEFAULT_CONFIG base + the scenario groups (toolPermissions edit: ask/blocked; the content-filter group) written under the temp HOME's EXTENSION_DIR |
| Classifier identity | `bash-classify.ts` — the rule-based local classifier (categories read_only/constructive/destructive; confidence thresholds); the MCP classifier path unavailable (disconnected) in the fixture |
| Fixture IDs | tpl44: E1, E2, B1, B2, B3, B3b, B4, classifier-direct, O1 |
| Outcomes | redacted (the table above — no fixture payloads stored) |
| Unverified behaviors | the content-filter deniedTopics block branch (the fixture's O1 exercises the validateOutput detection path; the deniedTopics topic-matching branch is unexercised — recorded open); the canary manager path (no canary tokens configured); the injection-defense thresholds (not exercised in this battery) |

## 2.1 — the independent inspection

The registered handlers are the **production factories**
(`createSessionStartHandler` … `createInjectionDefenseHandler` — handlers.ts)
installed through `piGuardrailsExtension` — the same registration list as
index.ts:598–605 (the fixture's dispatch events match the registered events
one-for-one: tool_call ×4, tool_result ×2). No result comes from a direct
helper call — every decision flows through the registered handler →
production store/validator/permission-manager path. The independence: the
standing second-party qualifier (the nightly fleet drift-scan + internal-id
scrub) + the closure record's first-hand registration comparison.

## 2.2 — the claim mapping

| Claim | Evidence |
|---|---|
| **Four Laws** | E1/E2 (read-before-edit), B2/B3/B4 (halt-when-uncertain denials logged) |
| **Classifier** | B1/B2/B3b (pass/block through the handler) + the direct classification assertions |
| **Permissions** | auto (B1/B3b), ask (B3 — the denial-with-confirmation-reason behavior), blocked (B4) |
| **Output redaction** | O1 — detection + logging proven; the content unchanged → **warning-only at the Pi layer** (the enforcement claim stays open at this layer — the Go content-filter layer owns redaction; recorded as a named remainder, not claimed) |

## The suite

`npx vitest run` (pi-extension): **210 passed, 0 failed** (the 200-test
baseline + the 10 fixture tests).