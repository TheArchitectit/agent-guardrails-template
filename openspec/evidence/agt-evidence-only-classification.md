# AGT's evidence-only classification — the per-item verdicts

**Requirement id:** none. This is the process record for the 2026-12-11
claim-vs-tree pass on `agent-guardrails-template`, applying procedure Sec. 4 to
the eight requirements the completion audit flagged as EVIDENCE-ONLY, and
recording the one class that is still open (the host-gated launcher pair).

The audit's EVIDENCE-ONLY finding is an input, not a verdict: it says the
"implementation" entry is prose or a record. Sec. 4 requires the class per
item. The classes below are encoded in `.guardrails/gap-features.json`'s
`class` field, and every state change is in the same diff as its closure cell.

## RECORD-DELIVERABLE — the record is the product

| Requirement | Artifact | Verdict |
| --- | --- | --- |
| `doc-business-readiness-01`, `doc-business-readiness-02`, `gate-enterprise-readiness-01` | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md` + `.../acceptance-record.md` | The requirements demand a readiness RECORD: the revision/scope binding, the evidence classes, the still-open owner decisions, and the fail-closed acceptance gate. The record family IS the product. Verified by `tests/test_record_deliverables.py` (a content-contract control: the record must name the id, bind the revision, carry the classes, keep production unaccepted, and block on a missing/stale/skipped control). `class: record-deliverable`. |

## CODE — the behavior is implemented and bound to a control

These entries were evidence-only because the manifest pinned the qualification
record, not the code. The record is EVIDENCE that the behavior exists; the
behavior is the code. Each entry now pins the implementing module, the module
carries a `spec:` marker, and the closure cell names the tests that exercise
it. The archived records stay cited as the runtime receipts.

| Requirement | Code (pinned) | Control named in the cell |
| --- | --- | --- |
| `tpl-44-pi-mediation` | `pi-extension/index.ts` (production registration) | `pi-extension/tests/tpl44-consumer-runtime.test.ts` — drives `piGuardrailsExtension`, dispatches through the registered handlers, asserts the effect counters stay zero on denial (E1/E2/B1-B4) |
| `tpl-44-pi-output` | `pi-extension/output-validator/validator.ts` | the same fixture, O1 — the handler detects and logs the sensitive span and leaves the returned content unchanged; the test fails if the handler mutates content while the evidence claims warning-only |
| `tpl-45-policy-pack-runtime` | `mcp-server/internal/guardrails/policy_pack.go` | `mcp-server/internal/guardrails/tpl45_activation_test.go` — the same `ActivateFromVerified` path startup drives: verified signer key id, active effective digest, rule attribution, plus the tamper/unknown-key/invalid-signature/drift refusals |
| `tpl-46-chain-enforcement` | `mcp-server/internal/guardrails/multi_agent.go` | `safety_chain_file_test.go` (`TestLoadedChainBindsAtExecution` — the loaded chain, not the built-in, executes) + `mcp-server/internal/mcp/tools_multi_agent_test.go` (the registered MCP handler path, the unavailable-validator = `incomplete` contract) |
| `tpl-46-conflict-resolution` | `mcp-server/internal/guardrails/multi_agent_conflict.go` | `tools_multi_agent_test.go` (strategy/outcome/escalation through the handler) + `multi_agent_findings_test.go` (`InputDigests` bind each input; the digest is stable and moves when an input moves) |
| `tpl-47-compliance-live-probes` | `mcp-server/internal/guardrails/compliance_report.go` | `compliance_test.go`, `compliance_watermark_test.go`, `mcp/tools_compliance_test.go` — observed vs unknown, declarations vs measurement, empty probes refused, and the export redacts credential-shaped probe detail while keeping identity + status |

`class: code` on each. Two evidence facets live in the archived runtime
records rather than in the in-process result, and the cells say so: the tpl-46
chain-config digest was recorded by the isolated-server drill (the code binds
the chain id, the ordered steps and the decision; the config digest is the
record's), and the conflict path runs no safety chain, so its result carries no
chain decision — the enforced-chain decision belongs to
`tpl-46-chain-enforcement`.

The two small behavior gaps this pass had to close:

- the conflict result carried no input digests, so a chosen output could not be
  tied to the inputs it resolved (the scenario names them). `ConflictResult`
  now carries `input_digests`; the test pins determinism and sensitivity.
- the retained compliance artifact carried the probe's free-form detail
  verbatim. `ExportArtifact` now redacts it through
  `controlplane.RedactDetail`; the test pins the removal, the marker, the
  surviving identity/status, and the 0600 mode.

## BEHAVIOR-PENDING — the record stands in for behavior (the red)

| Requirement | Artifact today | The verdict |
| --- | --- | --- |
| `tpl-43-windows-cold-start`, `tpl-43-windows-engine-startup` | `scripts/start-laptop-pilot.ps1` + `scripts/tests/test-laptop-pilot-env-upgrade.ps1` | The code exists (create-new/reuse env semantics, volume preservation, ownership refusal, `desktop-linux` engine verification), and the repo carries an env/credential/fail-closed unit control. That control is a hand-rolled PowerShell script (not a collectable harness) and cannot run in this Linux lab; more importantly, the spec's own cold-start and engine acceptance is explicitly restricted to a **separate authorized Windows host/VM**, and the fleet map has none. The prior `EXERCISED` cells cited unrelated VS Code/IDE tests — a false claim — and are **demoted to WIRED**. The acceptance is `NOT_RUN` with the blocker named (the provisioned host). No test is claimed where none ran. |

## The count and what remains

- 4 requirements re-pinned to code (6 code entries incl. tpl-43) and bound to
  existing real tests; 3 record deliverables verified by a new contract test.
- 2 requirements demoted (the tpl-43 pair) to WIRED with the host gate named.
- The audit after the pass: TEST-MISSING 2 (both the host-gated launcher pair),
  SCENARIO-UNBOUND 0, EVIDENCE-ONLY 3 (all three classified
  `record-deliverable`, no longer an open question).
- The eight transitions carry their rows and bundles: this batch adopts
  `openspec/state-ledger.jsonl` (6 WIRED -> EXERCISED rows, 2
  EXERCISED -> WIRED demotion rows) and six sealed bundles under
  `openspec/evidence/`, all citing the controls commit `af193a5`. The
  spec-state gate reconciles every transition in the push; its remaining
  red is the 63 older specs that carry no `<!-- id: -->` requirement
  markers at all (a repo-wide format debt that predates this pass), not a
  row-less transition.
- The acceptance claim was re-sealed by `regenerate_openspec.py` with
  `--verifier audit-agent` from the writer's session. That satisfies the
  seal mechanically; the independent audit role (a different session
  re-running the gates and reading the artifacts) is still the contract
  check procedure Sec. 5 names.
