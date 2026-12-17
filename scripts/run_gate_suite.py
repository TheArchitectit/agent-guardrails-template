#!/usr/bin/env python3
# // spec: fw-gate-suite-01, fw-gate-suite-02
"""run_gate_suite.py - run one AIGGP openspec gate, or summarize a suite run.

Why this exists
---------------
The fleet contract (.guardrails/openspec-gate-suite.json, aiggp-gate-suite/v1)
is that EVERY repository runs the same 29 gates in its own CI, and a gate the
repository cannot evaluate reports NOT_RUN with a named blocker rather than
being dropped. The gates themselves already terminate with the uniform
`gate-report:` line; what was missing here was a runner that:

  * resolves each gate from the manifest (script, runner, args) instead of a
    second hand-maintained list in the workflow;
  * tells the three verdicts apart - the gate passed, the gate refused
    (NOT_RUN, exit 3), the gate failed - and never turns the first two into
    each other;
  * carries this repository's DECLARED debt in one reviewable file
    (.guardrails/openspec-gate-debt.json) instead of an inline `|| true`:
      - `not_run`   a gate this tree cannot evaluate, with its blocker named;
      - `accepted`  a gate whose failure is known, named and owned;
      - `ratchet`   a gate whose failure count may SHRINK but never grow - the
                    hub's own completion-audit pattern, applied to the two
                    surfaces whose red is recorded debt (unbacked claims, and
                    the four requirements with a recorded absence and no proof).
    An accepted failure is still printed as a FAILURE with its gate-report line
    and its reason: it is accepted debt, never a pass. A failure that is not
    declared is fatal, and a ratchet that grew is fatal.

Usage:
  python3 scripts/run_gate_suite.py --gate <id>      # one gate (CI: one step)
  python3 scripts/run_gate_suite.py --summary        # the run's verdicts
  python3 scripts/run_gate_suite.py --list           # the manifest, resolved

Exit: 0 the gate passed / is NOT_RUN / its declared debt holds; 1 the gate
failed and nothing declares it; 3 nothing was evaluated (an empty manifest is
never green).
"""
from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SUITE = ROOT / ".guardrails" / "openspec-gate-suite.json"
DEBT = ROOT / ".guardrails" / "openspec-gate-debt.json"
STATE = ROOT / ".gate-suite-state.json"
EXIT_OK, EXIT_FAIL, EXIT_USAGE, EXIT_NOTHING = 0, 1, 2, 3


def verdict_log() -> Path:
    """The run-scoped gate-report log the NOT_RUN monitor reads.

    gate_report.py appends its own lines when GATE_REPORT_LOG is exported;
    when it is not (this repository's CI), the runner records each gate's
    gate-report lines here. The path matches the workflow's monitor step
    ($RUNNER_TEMP/gate-verdicts.log) on a runner and a gitignored file at the
    repo root locally, so one log serves both."""
    env = os.environ.get("GATE_REPORT_LOG", "").strip()
    if env:
        return Path(env)
    runner_temp = os.environ.get("RUNNER_TEMP", "").strip()
    if runner_temp:
        return Path(runner_temp) / "gate-verdicts.log"
    return ROOT / ".gate-suite-verdicts.log"


def append_verdicts(out: str) -> None:
    """Record this gate's gate-report lines for the NOT_RUN monitor.

    A gate that feeds the log itself (GATE_REPORT_LOG exported, gate_report.py
    appends) is not duplicated here. Every suite gate, whatever its language,
    terminates with the uniform gate-report line, so the runner is the one
    place that can collect all of them."""
    if os.environ.get("GATE_REPORT_LOG", "").strip():
        return
    lines = [ln for ln in out.splitlines() if ln.startswith("gate-report:")]
    if not lines:
        return
    try:
        with verdict_log().open("a", encoding="utf-8") as fh:
            for line in lines:
                fh.write(line + "\n")
    except OSError as exc:
        print(f"gate-suite: warning - cannot write the verdict log "
              f"{verdict_log()}: {exc}", file=sys.stderr)


def load_json(path: Path, what: str):
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        print(f"gate-suite: cannot read {what} at {path}: {exc}", file=sys.stderr)
        return None


def gates() -> list[dict]:
    doc = load_json(SUITE, "the gate manifest") or {}
    return doc.get("gates", [])


def gate_by_id(gid: str) -> dict | None:
    for g in gates():
        if g.get("id") == gid:
            return g
    return None


def debt() -> dict:
    doc = load_json(DEBT, "the gate debt declaration") or {}
    doc.setdefault("accepted", {})
    doc.setdefault("not_run", {})
    return doc


def record(entry: dict) -> None:
    """Append this gate's verdict to the run state the summary reads."""
    state = load_json(STATE, "the run state") or {"gates": []}
    state["gates"] = [g for g in state.get("gates", []) if g.get("id") != entry["id"]]
    state["gates"].append(entry)
    STATE.write_text(json.dumps(state, indent=1) + "\n", encoding="utf-8")


def run_gate(g: dict) -> tuple[int, str]:
    args = list(g.get("args", []))
    base = os.environ.get("GATE_SUITE_BASE", "").strip()
    head = os.environ.get("GATE_SUITE_HEAD", "").strip()
    zero = not base or set(base) == {"0"}
    # The range-taking gates get the PUSH's range when CI supplies one.
    # `regression_check.py --all` on a clean checkout evaluates nothing, and
    # zero evaluated inputs is never green (the gate's own --fail-if-empty
    # contract), so the manifest's `--all` is replaced by the real range and
    # the suite refuses to run it without one.
    if g["id"] == "regression":
        if zero:
            return 3, (
                "gate-suite: regression NOT_RUN - no GATE_SUITE_BASE for this "
                "event, and `regression_check.py --all` over a clean tree "
                "evaluates nothing (the gate's --fail-if-empty contract). "
                "Supply GATE_SUITE_BASE/GATE_SUITE_HEAD; do not fall back to "
                "--all.\n")
        args = ["--base", base, "--head", head or "HEAD"]
        if g.get("merge_base"):
            args.append("--merge-base")
    if g["id"] == "spec-state" and not zero:
        args = ["--base", base, "--head", head or "HEAD"]
    # The monitor reads the run's verdict log; the manifest names gate-fleet.tsv
    # from the fleet harness. Point it at the log this runner writes instead
    # (the dedicated CI step reads the same log at the end of the run).
    if g["id"] == "not-run-monitor":
        log = str(verdict_log())
        if "--report" in args and args.index("--report") + 1 < len(args):
            args[args.index("--report") + 1] = log
        else:
            args += ["--report", log]
    cmd = [g["runner"], str(ROOT / "scripts" / g["script"])] + args
    p = subprocess.run(cmd, cwd=str(ROOT), capture_output=True, text=True,
                       encoding="utf-8", errors="replace")
    out = (p.stdout or "") + (p.stderr or "")
    append_verdicts(out)
    return p.returncode, out


def ratchet_completion_audit(out: str) -> tuple[int, list[str]]:
    """The completion audit's red: TEST-MISSING + SCENARIO-UNBOUND findings."""
    tmp = ROOT / ".gate-suite-audit.json"
    p = subprocess.run([sys.executable, str(ROOT / "scripts" / "implementation_audit.py"),
                        "--root", str(ROOT), "--report", "--json", str(tmp)],
                       cwd=str(ROOT), capture_output=True, text=True,
                       encoding="utf-8", errors="replace")
    try:
        doc = json.loads(tmp.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return -1, []
    finally:
        tmp.unlink(missing_ok=True)
    ids = [f"{f['cap']}/{f['req']}" for f in doc.get("findings", [])
           if f.get("kind") in ("TEST-MISSING", "SCENARIO-UNBOUND")]
    return len(ids), sorted(ids)


UNPROVEN = re.compile(r"^openspec-proof: unproven \(\d+\): (.+)$", re.M)


def ratchet_proof_gate(out: str) -> tuple[int, list[str]]:
    """The proof gate's red: the recorded-absence requirements, by id."""
    m = UNPROVEN.search(out)
    if not m:
        return -1, []
    ids = [i.strip().split("/")[-1] for i in m.group(1).split(",") if i.strip()]
    return len(ids), sorted(ids)


RATCHETS = {
    "completion-audit": ratchet_completion_audit,
    "proof-gate": ratchet_proof_gate,
}


def one_gate(gid: str) -> int:
    g = gate_by_id(gid)
    if g is None:
        print(f"gate-suite: {gid} is not a gate in {SUITE.name} - an unknown gate "
              f"evaluates nothing, which is never a pass", file=sys.stderr)
        return EXIT_NOTHING
    d = debt()
    accepted = d["accepted"].get(gid)
    blocked = d["not_run"].get(gid)

    # A declared NOT_RUN is a boundary this tree cannot cross, named. It is
    # recorded as NOT_RUN and the gate is not executed: running it would only
    # produce a stack trace, which is not a verdict.
    if blocked is not None:
        print(f"gate-suite: {gid} NOT_RUN - {blocked['blocker']}")
        record({"id": gid, "verdict": "NOT_RUN", "blocker": blocked["blocker"]})
        return EXIT_OK

    rc, out = run_gate(g)
    print(out, end="" if out.endswith("\n") else "\n")

    if gid in RATCHETS and rc != 0:
        count, ids = RATCHETS[gid](out)
        baseline = (accepted or {}).get("ratchet", {}).get("baseline")
        allowed = set((accepted or {}).get("ratchet", {}).get("accepted_ids", []))
        reason = (accepted or {}).get("reason", "")
        if count < 0:
            print(f"gate-suite: {gid} FAIL - the ratchet metric could not be read "
                  f"from the gate's own output; an unreadable count is a failure, "
                  f"never an acceptance")
            record({"id": gid, "verdict": "FAIL", "rc": rc})
            return EXIT_FAIL
        grew = [i for i in ids if i.split("/")[-1] not in allowed] if allowed else []
        if (baseline is not None and count > baseline) or grew:
            print(f"gate-suite: {gid} FAIL - the red GREW to {count} "
                  f"(baseline {baseline}); new: {grew[:5]}. The debt may shrink, "
                  f"never grow.")
            record({"id": gid, "verdict": "FAIL", "rc": rc, "count": count})
            return EXIT_FAIL
        print(f"gate-suite: {gid} FAIL-ACCEPTED - {count} named item(s) "
              f"(baseline {baseline}); {reason}")
        record({"id": gid, "verdict": "FAIL-ACCEPTED", "count": count,
                "baseline": baseline, "reason": reason})
        return EXIT_OK

    if rc == 0:
        if accepted is not None and "ratchet" not in (accepted or {}):
            print(f"gate-suite: {gid} OK - DEBT CLEARED: the gate passes, so its "
                  f"entry in {DEBT.name} is stale; delete it in the same diff.")
        else:
            print(f"gate-suite: {gid} OK")
        record({"id": gid, "verdict": "OK"})
        return EXIT_OK
    if rc == 3:
        print(f"gate-suite: {gid} NOT_RUN - the gate evaluated nothing; that is "
              f"the gate's own honest verdict (exit 3), never a pass")
        record({"id": gid, "verdict": "NOT_RUN", "blocker": "gate exit 3"})
        return EXIT_OK
    if accepted is not None:
        print(f"gate-suite: {gid} FAIL-ACCEPTED - {accepted.get('reason', '')}")
        record({"id": gid, "verdict": "FAIL-ACCEPTED", "rc": rc,
                "reason": accepted.get("reason", "")})
        return EXIT_OK
    print(f"gate-suite: {gid} FAIL - exit {rc}, and no entry in {DEBT.name} "
          f"declares it. A failure nobody declared is not debt; it is a defect.")
    record({"id": gid, "verdict": "FAIL", "rc": rc})
    return EXIT_FAIL


def summary() -> int:
    state = load_json(STATE, "the run state")
    if not state or not state.get("gates"):
        print("gate-suite: NOTHING SCANNED - no gate recorded a verdict; an empty "
              "run is a failure, never a green", file=sys.stderr)
        return EXIT_NOTHING
    entries = state["gates"]
    seen = {e["id"] for e in entries}
    missing = [g["id"] for g in gates() if g["id"] not in seen]
    ok = [e for e in entries if e["verdict"] == "OK"]
    not_run = [e for e in entries if e["verdict"] == "NOT_RUN"]
    accepted = [e for e in entries if e["verdict"] == "FAIL-ACCEPTED"]
    failed = [e for e in entries if e["verdict"] == "FAIL"]
    print(f"gate-suite: {len(entries)}/{len(gates())} gate(s) reported - "
          f"{len(ok)} OK, {len(not_run)} NOT_RUN (named), "
          f"{len(accepted)} FAIL-ACCEPTED (declared debt), {len(failed)} FAIL")
    for e in not_run:
        print(f"  NOT_RUN        {e['id']}: {e.get('blocker', '')}")
    for e in accepted:
        detail = (f"{e['count']} item(s), baseline {e['baseline']}"
                  if "count" in e else f"exit {e.get('rc')}")
        print(f"  FAIL-ACCEPTED  {e['id']}: {detail} - {e.get('reason', '')}")
    for e in failed:
        print(f"  FAIL           {e['id']}: exit {e.get('rc')}")
    if missing:
        print(f"gate-suite: NOTHING SCANNED for {len(missing)} gate(s): "
              f"{', '.join(missing[:10])} - a gate that never reported is not a "
              f"pass")
    if failed or missing:
        return EXIT_FAIL
    return EXIT_OK


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--gate")
    ap.add_argument("--summary", action="store_true")
    ap.add_argument("--list", action="store_true")
    ap.add_argument("--reset", action="store_true", help="clear the run state")
    args = ap.parse_args()
    if args.reset:
        STATE.unlink(missing_ok=True)
        # A stale verdict log would let a previous run's rows shade this run's
        # monitor; start each run with an empty log.
        verdict_log().unlink(missing_ok=True)
        return EXIT_OK
    if args.list:
        for g in gates():
            print(f"{g['id']}\t{g['runner']} scripts/{g['script']} {' '.join(g.get('args', []))}")
        return EXIT_OK
    if args.summary:
        return summary()
    if not args.gate:
        return EXIT_USAGE
    return one_gate(args.gate)


if __name__ == "__main__":
    sys.exit(main())
