#!/usr/bin/env bash
# // spec: fw-gate-suite-01
# The AIGGP openspec gate suite, in manifest order, through the SAME runner CI
# uses (scripts/run_gate_suite.py) so a local run and a CI run share one policy
# about OK / NOT_RUN / FAIL-ACCEPTED / FAIL. A gate that fails and is not
# declared debt takes the run down; the summary names it.
#
#   GATE_SUITE_BASE=<rev> GATE_SUITE_HEAD=<rev> bash scripts/run-openspec-gates.sh .
set -uo pipefail
root="${1:-.}"
rc=0
for gate in $(python3 "$root/scripts/run_gate_suite.py" --list | cut -f1); do
  python3 "$root/scripts/run_gate_suite.py" --gate "$gate" || rc=1
done
python3 "$root/scripts/run_gate_suite.py" --summary || rc=1
exit $rc
