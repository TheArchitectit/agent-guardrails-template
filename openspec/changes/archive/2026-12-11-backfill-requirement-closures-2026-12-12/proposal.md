# Close the requirement proofs the id backfill made visible

## Why

The 2026-12-12 id-assignment pass (`openspec/evidence/requirement-id-assignment-2026-12-12.md`)
gave all 136 published requirements an identity. The completion audit
(`implementation_audit.py`, measured at `83f9393e`) then reported what the old
title-keyed closure tables could not:

| Run | requirements | scenarios | named tests | TEST-MISSING | EVIDENCE-ONLY |
|---|---:|---:|---:|---:|---:|
| before (`861fbf4`) | 11 | 33 | 114 | 2 | 3 |
| at `83f9393e` | **136** | **234** | 114 | **127** | 3 |

Two facts produced the 127:

1. The closure tables keyed their rows by a title token
   (`| instruction-channel separation |`, `| bundle-declared categories |`), not
   by the requirement id, and 44 of the 69 specs carried no closure table at
   all. No claim could be attributed to an id, so the audit correctly reported
   "names no verification".
2. The 2 `tpl-43-windows-*` requirements are host-gated: the launcher
   acceptance needs an authorized Windows host the fleet does not have.

## What this change does

Per requirement, one of three honest verdicts, recorded in the closure cell and
in a `openspec/state-ledger.jsonl` row (cell + row + sealed bundle in one diff;
the row cites the marker commit):

- **EXERCISED** — the requirement's scenarios are exercised by named tests that
  now carry `spec: <id>`; the tests were run green at the recorded base and the
  run is sealed in `openspec/evidence/<id>/`. The control fails when the
  behavior breaks (assertions on the returned content, the block decision, the
  digest, the retention path — not on source text).
- **WIRED** — the implementation exists and no test is bound, or the demanded
  behavior is only partly implemented. These stay red in the completion audit
  and the gap is named in the verification column.
- **NOT_RUN** — nothing backs the requirement. Left without a closure cell so
  the audit keeps reporting it.

Procedure Sec.4 classification is encoded in `.guardrails/gap-features.json` for
the requirements whose deliverable is a document or a record
(`doc-deliverable` / `record-deliverable`); a code requirement never earns a
binding from prose.

## Non-goals (the rejected patterns)

- No mass promotion: a cell is never EXERCISED without a named test that cites
  the id and a sealed, green run of that test.
- No gate is weakened or edited.
- No fabricated row: every row's `opened..landed` window touches a HEAD-resident
  file carrying the requirement marker.
- The 2 `tpl-43-windows-*` requirements stay unbound (no authorized Windows
  host; NOT_RUN is the honest state).

## Acceptance

- `implementation_audit.py` TEST-MISSING drops by exactly the bound count; every
  remaining finding is named with its blocker.
- `openspec_proof_gate.py --check` reports the binding surface honestly: every
  requirement with an artifact is BOUND; the four requirements that have no
  artifact (the three NOT_RUN owner/consumer items and the register-identity
  item) are reported unproven. A recorded absence is not a proof, so they are
  not given a fabricated binding.
- `spec_state_gate.py --repo .` OK for each pushed range.
- `npx @fission-ai/openspec validate --all --strict` passes.
