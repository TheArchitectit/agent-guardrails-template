# The `83f9393` spec-state class, triaged (2026-12-12)

## What the history shows

`spec_state_gate.py` reconciles **the push**, never history in perpetuity
(procedure Sec. 7). Re-measured today:

| Range | Verdict |
|---|---|
| `83f9393^..83f9393` | **FAIL** - 86 rows added with no state edit |
| `83f9393..4f3bd48` (the next push) | OK |
| `4514ddb^..4514ddb` (the gate-suite batch) | OK |
| `4514ddb..89837cf` (the closure batch) | OK |

Every push after `83f9393` reconciles. The violation is confined to one
historical commit and is not a live defect.

## Why it happened

`83f9393` ("assign requirement ids to the 63 unmarked capabilities") re-keyed
closure tables from title tokens to requirement ids **and** appended a
`WIRED` row for each requirement it keyed. The cells already said `WIRED`
under the title spelling, so the gate reads the state as unchanged in that
range: a row whose transition is a re-key, not a transition. The ledger schema
has no "renamed the subject" row, and a `from == to` row is rejected as
"not a transition" (row validation, design 1.1).

## Why it is recorded, not repaired

The repair the procedure offers for a state/row disagreement is a **forward
demote/re-promote pair** (procedure Sec. 3) - never a rewrite of history.
Here that pair would have to demote 86 requirements and re-promote them in two
new commits purely to re-state a state they never left. That would:

- add 172 rows whose only content is "we edited the ledger to satisfy a reader
  of an old range";
- make the *current* per-push reconciliation pass while claiming two
  transitions that did not happen - a fabricated record, which is the failure
  mode the gate exists to prevent;
- does not change what the old range says, because a full-range re-audit compares
  NET state and a pair inside one range cancels (the triage in the hub's
  `docs/qa/UNIT3-HUB-RECONCILIATION.md`, G1).

The honest disposition is the one recorded here: the commit is a known
historical violation, the class is understood (id re-key read as a state
edit), the pushes after it reconcile, and the lesson - *write the row in the
same commit as the cell, and never add a row for a state the cell already
carries* - is the procedure's own Sec. 3 rule.

## What would change this

If a full-history audit is ever made a gate, the range needs the triage
classes the hub's G1 document names (prior-state artifacts, pair cancellation,
marker-window rows) rather than a per-row demand. Until then, per-push is the
contract and this commit is a documented exception, not a silent one.

Measured with `scripts/spec_state_gate.py --base <rev> --head <rev>` at
`89837cf`.
