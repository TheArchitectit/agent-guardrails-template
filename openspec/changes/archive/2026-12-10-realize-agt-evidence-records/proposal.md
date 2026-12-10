# Realize the AGT evidence records (11 items)

> **Status:** Realized. The eleven recorded-absence gap entries convert to
> implementation entries pinning the evidence records that already exist in
> the archived qualification packages (and the tpl-43 launcher). AGT 11/11
> with zero recorded absences.

## Why

The proof closure bound AGT's 11 requirements as recorded absences — the
tpl-43..47 evidence records and the business-readiness records were treated
as document-side/process gaps. But the qualification phase (2026-12-09) had
already produced the records: the archived packages carry the evidence docs,
and each doc satisfies its requirement's record shape. The gap was the proof
surface, not the artifact — the closure phase never converted the entries.

## What Changes

- The gap-manifest entries convert from `absence` to `implementation`
  (path + sha256) — the evidence record is the proof surface, hash-pinned.
- The tpl-43 pair pins the launcher itself (`scripts/start-laptop-pilot.ps1`
  — the PowerShell implementation; outside the marker-scan extensions).
- The ledger: AGT 11/11, zero recorded absences.

## The records (the conversions)

| Requirement | Record |
|---|---|
| doc-business-readiness-01/02, gate-enterprise-readiness-01 | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md` — the four evidence classes (Specified / Hermetically exercised / Operationally observed / Accepted), the exact review SHA, the gate results, and the accepted class kept open with the owner (the readiness-02 shape: the decision stays open when its owner, environment, criteria, or receipt is unavailable). |
| tpl-44-pi-mediation, tpl-44-pi-output | `.../2026-12-09-tpl44-pi-consumer-runtime-evidence/evidence/consumer-runtime-2026-12-09.md` — the production registration (`piGuardrailsExtension`), the effect counters (a denial precedes the effect by construction), the scenario matrix, the 210-test pi-extension suite. |
| tpl-45-policy-pack-runtime | `.../2026-12-09-tpl45-policy-pack-activation-evidence/evidence/policy-pack-activation-2026-12-09.md` — the lock record, the pack digest, the out-of-band trusted key set, the Tpl45 battery (7 tests). |
| tpl-46-chain-enforcement, tpl-46-conflict-resolution | `.../2026-12-09-tpl46-multi-agent-enforcement-evidence/evidence/multi-agent-enforcement-2026-12-09.md` — the digest-recorded safety-chain config, the registered validation tool, all four conflict strategies, the trace (registry → dispatch → chain → result), the claim boundary. |
| tpl-47-compliance-live-probes | `.../2026-12-09-tpl47-compliance-live-probe-evidence/evidence/tpl47-measured-report-eu-ai-act.json` — the measured report: each covered control derived from a named live probe result. |
| tpl-43-windows-cold-start, tpl-43-windows-engine-startup | `scripts/start-laptop-pilot.ps1` — the launcher: create-new env semantics, validate-and-reuse on restart, volume preservation, the `desktop-linux` context with the engine verification. |

## Design notes

- The implementation entries are hash-pinned: an edit to an evidence doc
  drifts the proof and the `--check` fails until the ledger is rebuilt —
  the same discipline as a source marker, one channel over.
- The launcher pair: the launcher is the coded work (the requirement is
  launcher behavior); the Windows-host acceptance run is the gate's receipt,
  recorded where the acceptance lives (the scoped archive records the gate;
  the provisioned host run is the owner-side remainder, labeled).
- The traceability gate: the eleven are gap-proven, not source-proven — the
  traceability ratchet counts source markers only, so AGT's advisory line
  reads 0/11; the proof gate (the hard gate) resolves all eleven.
