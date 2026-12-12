# Tasks - close-the-behaviour-pending-closures

Each requirement is one pair: the code + its control land first (the marker
commit the rows cite), then the closure cell + ledger row + sealed bundle.

## 1. CATEGORIES-AND-ACTIONS-01 - per-category corpus validation

- [x] 1.1 `mcp-server/internal/guardrails/content_filter_categories.go`: the
  `CategoryDeclaration` (actions, corpus, failure-modes) and both validators.
- [x] 1.2 `ContentFilterConfig.Validate` + `LoadContentConfig` call it; the
  documented `categories:` block parses.
- [x] 1.3 `content_filter_categories_test.go`: the scenario (a category with no
  corpus or failure modes is refused, naming both fields), the action-set and
  duplicate refusals, the policy/declaration disagreements, and the loader seam.

## 2. POLICY-AND-CONFORMANCE-01 - the destructive-action consumer

- [x] 2.1 `destructive_action.go`: the decision at the action boundary, the
  registry-backed consumer, and the Engine method.
- [x] 2.2 `handleProjectDelete` refuses and escalates a delete justified only by
  third-party/unverifiable content; `guardrail_project_delete`'s schema declares
  `justification_provenance_ids` (the schema/handler conformance gate caught the
  drift until it did).
- [x] 2.3 `destructive_action_test.go`: third-party-only refused, unverifiable
  refused, first-party carries, no-citation falls through, an unresolved id is
  unverifiable, and the end-to-end Engine path over the ingest registry.

## 3. SANDBOX-CONFORMANCE-AND-EVIDENCE-03 - the claim boundary

- [x] 3.1 `sandbox_evidence_class.go`: the one evidence class, the validation,
  and `AssertEscapeResistance` (always refuses).
- [x] 3.2 `RunSandboxCapabilityCheck` stamps the class and the false
  escape-resistance flag on every record.
- [x] 3.3 `sandbox_evidence_class_test.go`: the permitted-succeeds /
  denied-blocked pair is labeled capability-check evidence only; a record
  claiming escape resistance is refused; the refusal names the profile and the
  suite that would be required.

## 4. TEST-FIXTURE-PERMISSIONS-01 - the umask-independent fixture

- [x] 4.1 `writeFixtureMode` establishes the intended mode with an explicit
  Chmod and asserts the result; `writeTrustFile` uses it.
- [x] 4.2 `fixture_mode_umask_test.go`: the group-readable fixture keeps 0640
  under umask 0077 and 0022, the production reader rejects it, and the result is
  identical under both umasks.
- [x] 4.3 Mutation check: removing the Chmod turns the control red (the
  fixture lands 0600 under umask 0077 and the test fails).

## 5. Close the cells

- [x] 5.1 Four closure cells -> EXERCISED with their tests named; four ledger
  rows (opened `4514ddb`, landed = the marker commit) with sealed bundles.
- [x] 5.2 `control-plane.manifest.json`: content-filter 1.1.2 and
  sandbox-isolation 1.0.7 digests recomputed over the new source paths.
- [x] 5.3 Record the four absences in `.guardrails/openspec-gate-debt.json`
  (the proof-gate ratchet's accepted ids) and in their cells; they are NOT in
  `gap-features.json` because the acceptance seal refuses a proof surface that
  carries an absence (measured: it dropped 19 gap proofs and reported 17
  unproven, so the entry was reverted).
- [x] 5.4 Regenerate, archive, `openspec validate --all --strict`,
  `spec_state_gate --repo .` OK, completion red 21 -> 17 measured; ratchet baseline moved to 17 (the thirteen
  host-gated stay WIRED with their blockers named; the ratchet baseline moves
  with the measurement).
