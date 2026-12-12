# Finding: an accepted proof-gate red masks a second failure class

**Measured at `85476c30` and `0d398a5`, 2026-12-13. Detector lives in the hub
(`scripts/run_gate_suite.py`); the fix belongs there, not in a repo writer's
tree.**

## The defect

`run_gate_suite.py` accepts a ratcheted gate by counting one line of the
gate's output:

```python
UNPROVEN = re.compile(r"^openspec-proof: unproven \(\d+\): (.+)$", re.M)
```

`openspec_proof_gate.py --check` fails for **two** reasons and prints both:

```
openspec-proof: hash-drift (3): …        # the artifact changed under the ledger
openspec-proof: unproven (4): …          # the requirement has no artifact
openspec-proof: HARD GATE FAILURE — 7 proof failure(s).
```

The runner reads only the `unproven` line. At `85476c30` the gate failed with
**7** failures and the suite reported `proof-gate FAIL-ACCEPTED — 4 item(s)`,
because the three `hash-drift` entries (`OPENSPEC-ARCHIVE-PROVENANCE-01`,
`OPENSPEC-CATALOG-IDENTITY-01`, `OPENSPEC-STRICT-VALIDATION-01` — all three
markers sit on `tests/test_openspec_process_controls.py`, edited by that commit
without a ledger rebuild) were invisible to the ratchet.

Reproduce:

```bash
python3 scripts/openspec_proof_gate.py --root . --check   # exit 1, 7 failures at 85476c30
python3 scripts/run_gate_suite.py --gate proof-gate       # FAIL-ACCEPTED, 4 items
```

## Why it matters

A declared absence is honest. A drift **riding** on a declared absence is not:
the debt entry says "four requirements have no artifact", and the run reported
exactly that number while the gate was failing for a different reason as well.
That is the masking class F4 removed from the CI workflow's `if: always()`
chain, reappearing inside the runner's parser.

## What this repository did about it

- Fixed the **instance**, not the detector: `regenerate_openspec.py` rebuilt the
  proof ledger at `0d398a5`, so `hash-drift (3)` is gone and the gate's failure
  is now exactly the three declared absences. The number the runner reads and
  the number the gate means are the same number again.
- Did **not** edit the vendored runner: the detector is hub-owned (Stream C rule
  — fix a gate defect where it lives). Patching the copy here would diverge the
  fleet's 29-gate runner by repo.

## The shape of the hub fix

The ratchet must fail when the gate's own summary line reports more failures
than the declared debt accounts for, e.g. parse `HARD GATE FAILURE — (\d+)`
and compare it with `count`, or refuse to accept a gate that printed
`hash-drift` at all. A drift is never accepted debt: it means the binding moved,
and the repair is a rebuild after review.

Until then, a repo whose proof gate is declared debt should run `--check` and
read the `hash-drift` line by hand; a green suite line is not evidence that the
only red is the declared one.
