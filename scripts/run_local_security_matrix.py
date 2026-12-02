#!/usr/bin/env python3
"""Run the existing defensive security matrix commands from team-validation.yml.

The workflow remains the source of truth: this adapter reads each named row's
native ``run:`` steps and executes them in order, without maintaining a second
copy of package paths, test filters, flags, or helper script calls.
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github/workflows/team-validation.yml"
ROW_PREFIX = "security-matrix-"
GO_PASS = re.compile(r"^--- PASS:", re.MULTILINE)
GO_SKIP = re.compile(r"^[ \t]*--- SKIP:", re.MULTILINE)
GO_OK = re.compile(r"^ok\s+\S+\s+", re.MULTILINE)
GO_NO_TEST_FILES = re.compile(r"^\?\s+\S+\s+\[no test files\]", re.MULTILINE)
ISSUANCE_RECEIPT = "PASS: credential issuance security row"
ISSUANCE_TEST_PREFIX = "CREDENTIAL_TEST_PASS github.com/thearchitectit/guardrail-mcp/internal/auth "
ALLOWED_SETUP_ACTIONS = {
    "actions/checkout@11d5960a326750d5838078e36cf38b85af677262",
    "actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff",
}


class MatrixError(Exception):
    """A workflow row cannot be safely reproduced by this adapter."""


def load_rows() -> list[tuple[str, list[str]]]:
    try:
        import yaml
    except ImportError as exc:  # pragma: no cover - depends on environment
        raise MatrixError("PyYAML is required; install it with `python3 -m pip install pyyaml`.") from exc

    try:
        workflow = yaml.safe_load(WORKFLOW.read_text(encoding="utf-8"))
    except (OSError, yaml.YAMLError) as exc:
        raise MatrixError(f"cannot read workflow {WORKFLOW}: {exc}") from exc

    jobs = workflow.get("jobs") if isinstance(workflow, dict) else None
    if not isinstance(jobs, dict):
        raise MatrixError("workflow has no jobs mapping")

    rows: list[tuple[str, list[str]]] = []
    for job_id, job in jobs.items():
        if not job_id.startswith(ROW_PREFIX):
            continue
        if not isinstance(job, dict):
            raise MatrixError(f"{job_id}: job definition must be a mapping")
        unsupported_job = {"env", "defaults", "container", "services", "strategy"} & job.keys()
        if unsupported_job:
            raise MatrixError(
                f"{job_id}: unsupported job semantics: {', '.join(sorted(unsupported_job))}"
            )

        commands: list[str] = []
        for index, step in enumerate(job.get("steps", []), start=1):
            if not isinstance(step, dict):
                raise MatrixError(f"{job_id}: step {index} must be a mapping")
            if "run" not in step:
                action = step.get("uses")
                if action not in ALLOWED_SETUP_ACTIONS:
                    raise MatrixError(f"{job_id}: step {index} has unsupported or missing uses action {action!r}")
                unsupported_action_keys = step.keys() - {"name", "uses", "with"}
                if unsupported_action_keys:
                    raise MatrixError(
                        f"{job_id}: setup action step {index} has unsupported keys: "
                        f"{', '.join(sorted(unsupported_action_keys))}"
                    )
                continue
            unsupported_step = {"env", "working-directory", "shell", "continue-on-error", "if"} & step.keys()
            if unsupported_step:
                raise MatrixError(
                    f"{job_id}: step {index} has unsupported semantics: "
                    f"{', '.join(sorted(unsupported_step))}"
                )
            command = step["run"]
            if not isinstance(command, str) or not command.strip():
                raise MatrixError(f"{job_id}: step {index} has an empty or non-string run block")
            commands.append(command)

        if not commands:
            raise MatrixError(f"{job_id}: no runnable steps found")
        rows.append((job_id, commands))

    if not rows:
        raise MatrixError(f"no {ROW_PREFIX} jobs found in {WORKFLOW}")
    return rows


def run_step(job_id: str, index: int, command: str) -> None:
    print(f"SECURITY_STEP_START {job_id} {index}", flush=True)
    try:
        result = subprocess.run(
            ["bash", "-e", "-o", "pipefail", "-c", command],
            cwd=ROOT,
            text=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            check=False,
        )
    except OSError as exc:
        raise MatrixError(f"{job_id}: cannot start bash for step {index}: {exc}") from exc
    if result.stdout:
        print(result.stdout, end="" if result.stdout.endswith("\n") else "\n", flush=True)
    validate_step_result(job_id, index, command, result.returncode, result.stdout)


def validate_step_result(job_id: str, index: int, command: str, returncode: int, output: str) -> None:
    if returncode:
        raise MatrixError(f"{job_id}: step {index} failed with exit code {returncode}")

    # `go test` can exit successfully when a filter matches nothing, when a
    # package has no tests, or when an earlier package passes while a later
    # package is empty/skipped/cached. Reject those receipts row-wide.
    if re.search(r"\bgo\s+test\b", command):
        if not GO_PASS.search(output):
            raise MatrixError(f"{job_id}: step {index} passed without executing any Go tests")
        if GO_SKIP.search(output):
            raise MatrixError(f"{job_id}: step {index} contains a skipped Go test")
        if re.search(r"\[no tests to run\]|testing:\s+warning: no tests to run", output, re.IGNORECASE):
            raise MatrixError(f"{job_id}: step {index} contains a Go no-tests warning")
        if GO_NO_TEST_FILES.search(output):
            raise MatrixError(f"{job_id}: step {index} contains a Go package with no test files")
        if re.search(r"^ok\s+\S+\s+\(cached\)\s*$", output, re.MULTILINE):
            raise MatrixError(f"{job_id}: step {index} contains a cached Go package result")
        if not GO_OK.search(output):
            raise MatrixError(f"{job_id}: step {index} has no passing Go package result")

    if "scripts/run_local_security_credential_issuance.sh" in command:
        receipts = [line for line in output.splitlines() if line.startswith(ISSUANCE_TEST_PREFIX)]
        if ISSUANCE_RECEIPT not in output or len(receipts) != 10:
            raise MatrixError(f"{job_id}: step {index} did not emit all ten verified issuance test receipts")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("row", nargs="?", help="one security-matrix job ID (default: all rows)")
    parser.add_argument("--list", action="store_true", help="list rows and runnable step counts")
    args = parser.parse_args(argv)

    try:
        rows = load_rows()
        if args.row and args.list:
            raise MatrixError("choose either a row name or --list")
        if args.list:
            for job_id, commands in rows:
                print(f"{job_id}\t{len(commands)} runnable steps")
            return 0

        if args.row:
            selected = [row for row in rows if row[0] == args.row]
            if not selected:
                raise MatrixError(f"unknown row {args.row!r}; use --list to see available rows")
        else:
            selected = rows

        for job_id, commands in selected:
            print(f"SECURITY_ROW_START {job_id}", flush=True)
            for index, command in enumerate(commands, start=1):
                run_step(job_id, index, command)
            print(f"SECURITY_ROW_END {job_id} PASS", flush=True)
        print(f"SECURITY_MATRIX_PASS rows={len(selected)}", flush=True)
        return 0
    except MatrixError as exc:
        print(f"SECURITY_MATRIX_FAIL {exc}", file=sys.stderr, flush=True)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
