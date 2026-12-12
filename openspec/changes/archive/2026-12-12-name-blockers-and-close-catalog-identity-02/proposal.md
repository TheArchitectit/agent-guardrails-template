# Name every remaining blocker, and close the one that had an artifact

## Why

At `85476c30` the completion audit reported **17 TEST-MISSING** over 136
requirements: thirteen host-gated requirements and four recorded absences. The
queue's Stream B tail work for this repository was to answer, per requirement,
one of two questions:

1. can the behavior be demonstrated on an available host? (then close it)
2. if not, does the closure cell name *what would clear it* and *who owns it*?

The audit's own number was honest; the cells were not uniformly complete. Most
named the missing host but not the clearing condition or the accountable role,
so a reader could not tell whether the gap was waiting on an agent, an owner
decision, or hardware provisioning.

The four absences in `.guardrails/openspec-gate-debt.json` were checked one by
one. Three are genuinely absent: no consumer acceptance run, no selected
permission authority, no approved rollout inventory. The fourth,
`OPENSPEC-CATALOG-IDENTITY-02`, has an artifact — `TPL-55` reconciled the audit
work-item identifiers on 2026-11-26 and its evidence is archived — and the
requirement's invariant had no control holding it since.

## What changes

- **`OPENSPEC-CATALOG-IDENTITY-02` closes to EXERCISED** (RECORD-DELIVERABLE:
  the audit gap register IS the product). The control reads the register and
  fails when an identifier is duplicated, when the integration audit or
  verification queue names a work item the register does not carry, or when a
  row's archived evidence no longer resolves. The duplicate check is proved
  non-vacuous: it runs the same extraction over a text that carries a synthetic
  duplicate and requires it to be reported.
- The remaining **three absences** keep `NOT_RUN` and gain the clearing
  condition and the account role in the cell (`OPS-02`, `OPS-03`, `OPS-01`).
- The **thirteen host-gated requirements** keep `WIRED` and gain the same two
  facts: what clears the cell (`Deployment/pilot QA maintainers` `TPL-43` for
  the Windows launcher family, `IDE-03`/`IDE-05` for JetBrains, `TPL-33`/
  `RUN-03`/`TPL-37` for the Docker/Codex harness). No host available to this
  run clears any of them, and no agent-authored test can: the launcher and the
  plugin already exist, the harness already exists — what is missing is the
  host they must run on.
- The `version-truth` accepted failure is **surfaced as an owner decision**
  (`docs/qa/2026-12-13-owner-decisions.md`) rather than repaired: seven tags
  predate the agreement gate and writing CHANGELOG sections for releases
  nobody documented would fabricate history.

## Impact

`openspec/specs/` (five closure tables), `tests/` (one new control),
`.guardrails/openspec-gate-debt.json` (ratchets down), one sealed evidence
bundle, one ledger row, one owner-decision record. No gate is weakened; no row
is promoted without a control that fails when it breaks.

Measured: TEST-MISSING **17 → 16**; EVIDENCE-ONLY 17 → 18 (the closed
requirement is a record deliverable, so its class moves rather than hides).
