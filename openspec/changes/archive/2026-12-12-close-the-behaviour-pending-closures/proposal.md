# Close the four behaviour-pending halves

## Why

The 2026-12-12 proof backfill closed 121 of 136 requirements and left four as
**BEHAVIOR-PENDING** (procedure Sec. 4) - the requirement demands behavior, a
record stands in for it, and no control exists. They are the only four rows of
the backfill whose verification column names *why* it cannot name a test:

| Requirement | What was missing |
|---|---|
| `CATEGORIES-AND-ACTIONS-01` | per-category corpus + failure-mode validation (the config refused an undeclared action but accepted a category with no corpus and no failure-mode statement) |
| `POLICY-AND-CONFORMANCE-01` | the destructive-action consumer (trust policy existed at INGEST; nothing read it at the ACTION boundary) |
| `SANDBOX-CONFORMANCE-AND-EVIDENCE-03` | the claim boundary (the capability record carried the permitted/denied pair and nothing stopped a consumer reading it as escape resistance) |
| `TEST-FIXTURE-PERMISSIONS-01` | a umask-independent fixture control (the fixture forced its mode with an ad-hoc Chmod; no test ran it under a restrictive umask) |

A half control stays unbound: this change writes the behavior and the control
that fails when it breaks, then moves the four cells to EXERCISED with the
tests named.

## What Changes

1. **`content_filter_categories.go` + test.** A policy bundle declares a
   category with `actions`, `corpus` and `failure_modes`; validation refuses
   an empty action set, a missing corpus, a missing failure-mode statement, a
   duplicate declaration, an action the engine cannot apply, and a policy rule
   selecting an action the declaration does not allow - naming every missing
   field. The loader parses the block under the documented `content_filter:`
   wrapper (strict known-fields decoding).
2. **`destructive_action.go` + test, wired into `guardrail_project_delete`.**
   A destructive action justified ONLY by third-party or unverifiable content
   is blocked and escalated, naming the citations. One first-party
   justification carries it; an action citing nothing is not this policy's
   subject. The Engine resolves citation ids through the SAME registry the
   ingest path writes (`LookupProvenance`), and an id that does not resolve is
   unverifiable - never silently dropped. The tool schema gained the
   `justification_provenance_ids` array (the schema/handler conformance gate
   caught the drift until it did).
3. **`sandbox_evidence_class.go` + test.** Every capability record is stamped
   `safe-capability-check-only` with `escape_resistance_established: false`;
   validation refuses any other class or a true flag; `AssertEscapeResistance`
   always refuses and names what the run observed and what an escape claim
   would require (the escape-fixture conformance suite).
4. **`writeFixtureMode` + `fixture_mode_umask_test.go`.** The fixture writer
   establishes the intended mode with an explicit `Chmod` and then asserts it,
   so a group-readable fixture is really group-readable under umask 0077 and
   the production reader's rejection path is really exercised; the same
   fixture under umask 0022 produces the same result. Deleting the `Chmod`
   turns the control red (checked by mutation).
5. **Control-plane manifest.** `content-filter` and `sandbox-isolation` gained
   a source path each; their declared digests are recomputed over the new
   file sets (the manifest control in `internal/mcp` recomputes them from the
   tree and reds on drift).

## Non-goals

- No mass promotion and no changed requirement text: the four requirements keep
  their published normative text and scenarios.
- The thirteen host-gated requirements (Windows pilot, tpl-43, JetBrains,
  Docker/Codex) stay WIRED with their blockers named in the cells. A host this
  fleet does not have is not a test.
- The four requirements with no artifact stay unproven. Their absences are
  recorded in `.guardrails/openspec-gate-debt.json` (the proof-gate ratchet's
  accepted ids) and in their closure cells; a recorded absence is not a proof.
  They are deliberately NOT in `.guardrails/gap-features.json`: that manifest is
  the PROOF surface and `seal-gap-acceptance.py` refuses one carrying a recorded
  absence, so placing them there would drop nineteen gap proofs to report four
  absences.

## Impact

`mcp-server/internal/guardrails/` (4 new files + 2 tests + 2 edited),
`mcp-server/internal/mcp/{team_tool_project.go,tools_core_list_extended.go}`,
`control-plane.manifest.json`, `.guardrails/gap-features.json`,
`openspec/state-ledger.jsonl`, `openspec/evidence/<four bundles>`,
`openspec/specs/<four specs>` closure rows.
