# Tasks — name blockers and close catalog-identity-02

## 1. Find the artifact before accepting the absence

- [x] 1.1 `OPENSPEC-CATALOG-IDENTITY-02` — found: `TPL-55`
  (`openspec/changes/archive/2026-11-26-tpl55-reconcile-audit-work-item-identifiers/evidence.md`)
  recorded the identifier reconciliation (three duplicate `TPL-49`–`TPL-51`
  ids corrected, 56 unique rows, 15 moved blobs matched their original ids).
  The invariant had no control, so the artifact alone did not hold it.
- [x] 1.2 `EXTERNAL-CONSUMER-VERIFICATION-01` — no artifact; the closure cell's
  "no consumer acceptance run recorded" is complete. Kept `NOT_RUN`.
- [x] 1.3 `ORGANIZATION-SCOPED-DOCUMENT-ACCESS-01` — no artifact; the surfaces
  are inventoried and the permission authority is unselected. Kept `NOT_RUN`.
- [x] 1.4 `ROLLOUT-INVENTORY-AND-OWNERSHIP-01` — no artifact; no approved
  inventory exists. Kept `NOT_RUN`.

## 2. Give the one closable absence a control

- [x] 2.1 `tests/test_openspec_process_controls.py` - the control asserts
  unique register ids, companion-document resolution, and that every row's
  archived evidence still resolves; the duplicate assertion is proved
  non-vacuous against a synthetic duplicate.
- [x] 2.2 Closure cell `OPENSPEC-CATALOG-IDENTITY-02` → `EXERCISED`, class
  RECORD-DELIVERABLE, implementation the gap register, verification the
  control.
- [x] 2.3 Sealed bundle `openspec/evidence/openspec-catalog-identity-02/`
  citing the run (command + base) and the ledger row in the same push.

## 3. Make every remaining blocker name its clearing condition and owner

- [x] 3.1 Windows launcher family (`LOCAL-DOCKER-COMPOSE-PILOT-02/03/07/09/10/12`,
  `tpl-43-windows-cold-start`, `tpl-43-windows-engine-startup`): clearing
  condition = the separate authorized Windows host/VM; owner =
  Deployment/pilot QA maintainers (`TPL-43`); the acceptance status paragraph
  now says provisioning is an ownership action, not agent work.
- [x] 3.2 JetBrains (`IDE03-JETBRAINS-RUNTIME-01`, `JETBRAINS-PLUGIN-COMPATIBILITY-01`):
  clearing condition = a host that builds the plugin against the pinned
  platform and runs the verifier matrix; owners `IDE-03` / `IDE-05`.
- [x] 3.3 Docker/Codex (`MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-01/02/03`): clearing
  condition = an approved rootless engine, then a Codex client against the
  built digest, then the lab workflow receipt; owners `TPL-33` / `RUN-03` /
  `TPL-37`. The third cell records that the harness's argument guards are
  exercised here and says why that is not the requirement.
- [x] 3.4 The three remaining absences name their owner in the cell.

## 4. Surface the owner decisions (not the agents')

- [x] 4.1 `docs/qa/2026-12-13-owner-decisions.md` records the release-process
  decision (version-truth), the Windows host provisioning, the permission
  authority selection, and the rollout inventory approval.
- [x] 4.2 `.guardrails/openspec-gate-debt.json` ratchets down: proof-gate
  accepted ids 4 → 3, completion-audit baseline 17 → 16.

## 5. Ceremony

- [x] 5.1 `python3 scripts/regenerate_openspec.py --root .` (gap re-pin,
  acceptance re-seal, proof-ledger rebuild — which also clears the three
  hash-drift entries left by `85476c30` — index, checksums).
- [x] 5.2 `openspec archive name-blockers-and-close-catalog-identity-02`,
  `openspec validate --all --strict`, `spec_state_gate.py --repo .` over the
  pushed range.
- [x] 5.3 Re-run the 29-gate suite at the pushed head.
