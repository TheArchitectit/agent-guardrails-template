# The requirement-id assignment — 2026-12-12

**Requirement id:** none. This is the process record for the 2026-12-12
id-assignment pass on `agent-guardrails-template`. It records what was
assigned, the transitions the assignment created, and the red that remains.

## What changed

`openspec/specs/` held 69 published capabilities and 136 requirements, but only
6 capabilities (11 requirements) carried `<!-- id: ... -->` markers. The other
63 capabilities had no requirement identity at all, so the spec-state gate
reported them as `UNSUPPORTED` and the completion audit saw 11 of 136
requirements.

Every requirement now carries an id:

- scheme: `<CAPABILITY-SLUG>-NN`, uppercase, `NN` the requirement's 1-based
  heading position inside the capability, so the number is stable and unique
  even in `local-docker-compose-pilot`, where two requirements already carried
  `tpl-43-*` ids (positions 8 and 11; the new ids skip those numbers).
- 125 new ids; the 11 pre-existing ids are untouched.
- 69/69 specs now discover as requirement-bearing — the spec-state gate's
  `no requirement identifiers in the supported format` finding is gone.

## The completion audit, before and after

| Run | requirements | scenarios | named tests | TEST-MISSING | EVIDENCE-ONLY |
|---|---:|---:|---:|---:|---:|
| before (`861fbf4`) | 11 | 33 | 114 | 2 | 3 |
| after | **136** | **234** | 114 | **127** | 3 |

The 127 is the honest red: 125 newly visible requirements name no id-keyed
verification, and the two `tpl-43` host-gated requirements were already red.
`SCENARIO-UNBOUND`, `IMPL-MISSING`, and `UNCITED-BINDING` are 0 because no
newly assigned id has an id-keyed closure cell yet — the older closure tables
still key their rows by a title token (`| exact assembly-to-runtime binding |`),
not by a requirement id. The audit therefore cannot attribute those claims to
the new identity, and it correctly reports the requirement as naming no
verification rather than crediting an attribution it cannot make.

Of the 136 requirements, 130 carry a finding and 6 do not: the six previously
bound `tpl-44/45/46/47` controls whose claims are backed. No requirement is
invisible to the audit.

## The transitions the ids created

Adding an id changes a requirement's signature, so every requirement under a
`Status:` line became a transition. `openspec/state-ledger.jsonl` gained 86
rows in this diff:

- 83 `OPEN -> WIRED`, 3 `OPEN -> NOT_RUN` (`external-consumer-verification`,
  `organization-scoped-document-access`, `rollout-inventory-and-ownership` —
  the three whose own closure cells already said `NOT_RUN`).
- every row cites the marker commit `5740051`: its window
  (`861fbf4..5740051`) touches the artifact file that carries `spec: <id>` and
  still exists at HEAD. The artifacts are the ones the specs already name: the
  guardrail modules, the workflow/CI surfaces, the compose and pilot files, the
  team-CLI controls, and the archived qualification records for the
  record-shaped requirements.
- no `EXERCISED` row, no sealed bundle, and no promotion. A `WIRED` row means
  "the implementation/record exists, no sealed test claim" — the state the
  tpl-43 pair already uses.

The 39 requirements in the 25 capabilities with no `Status:` line and no
closure cell have ids but no row: their signature was `absent` before and
after, so the id assignment is not a ledger transition for them.

## The status demotion

34 capabilities said `Status: CLOSED (EXERCISED n)` while none of their
requirements had ever been bound to an id, a citing test, or a sealed bundle.
Keeping a terminal status beside non-terminal rows is exactly the false green
the ratchet rejects, so those 34 status lines are demoted to:

`Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells
predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)`

This is a demotion with its rows in the same diff, not a rewrite: the
requirement-level `from` is `OPEN` because no requirement state was ever
ledgered. Re-promotion is earned later, one requirement at a time, by a named
test that cites the id and a sealed run bundle. The five fully-id'd terminal
capabilities (compliance-probe, multi-agent, pi-consumer, policy-pack, and the
record-deliverable business-readiness family) keep `CLOSED` — their rows and
bundles already exist.

`openspec/INDEX.md` is refreshed from the tree: 69 specs — CLOSED 5 | OPEN 38 |
UNKNOWN 26 (it previously said 68 specs and listed 68; the business-readiness
spec was missing).

## The proof ledger

`openspec-proof-ledger.json` is rebuilt for the new identity set:
**70/136 requirements carry a source-marker proof; 63 are unproven**, and 3 of
those are bound by the gap manifest (the business-readiness record family).
The 63 are the requirements whose only artifact is a document (7 record-shaped
rows — `.md` is not a proof-scan extension) and the 25 no-status capabilities
whose implementation was not researched in this pass. A proof here is a
binding certificate (id -> artifact -> sha256), never a completion
certificate; the audit above is the completion view.

## What remains, and why

1. **125 requirements have no bound test.** Binding requires the next pass:
   re-key one closure table to its ids, name the test that cites the id, run it
   green, and seal the bundle — family by family. Doing it mechanically here
   would be mass-promotion of unsealed claims, or a rewrite of tables this
   change did not read. Left unbound and reported, deliberately.
2. **The old closure cells are title-keyed.** They still assert `EXERCISED`;
   the ids above them do not. Re-keying a cell to an id is what turns that
   prose claim into a ledgered one and forces either a bundle or a demote — the
   per-family work in item 1.
3. **The 2 `tpl-43` host-gated requirements** stay `TEST-MISSING`/`WIRED`: the
   cold-start and engine acceptance needs an authorized Windows host the fleet
   does not have.
4. **`semantic-scan.mjs` is red on 3 `useEffect` findings** in
   `examples/typescript/**` — unchanged files, pre-existing on `861fbf4`, not
   introduced here. Reported, not fixed.
