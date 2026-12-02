"""Source and execution checks for the workflow-backed security matrix adapter."""

from __future__ import annotations

import importlib.util
import subprocess
import sys
from pathlib import Path
from unittest.mock import patch

import yaml


ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github/workflows/team-validation.yml"
RUNNER = ROOT / "scripts/run_local_security_matrix.py"
SPEC = importlib.util.spec_from_file_location("run_local_security_matrix", RUNNER)
assert SPEC and SPEC.loader
runner = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(runner)


def test_all_security_rows_have_nonempty_runnable_steps_in_workflow_order():
    workflow = yaml.safe_load(WORKFLOW.read_text(encoding="utf-8"))
    expected = [job_id for job_id in workflow["jobs"] if job_id.startswith("security-matrix-")]
    rows = runner.load_rows()

    assert [job_id for job_id, _ in rows] == expected
    assert len(rows) == 29
    assert "security-matrix-credential-issuance" in expected
    for job_id, commands in rows:
        assert commands, job_id
        assert all(isinstance(command, str) and command.strip() for command in commands), job_id


def test_list_reports_each_row_and_step_count():
    result = subprocess.run(
        [sys.executable, str(RUNNER), "--list"],
        cwd=ROOT,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=False,
    )

    assert result.returncode == 0, result.stderr
    assert result.stdout.count("security-matrix-") == 29
    assert "security-matrix-secret-redaction\t3 runnable steps" in result.stdout
    assert "security-matrix-credential-issuance\t1 runnable steps" in result.stdout


def test_go_test_receipt_requires_a_passing_test_and_package():
    runner.validate_step_result(
        "security-matrix-test", 1, "go test ./pkg -count=1 -v", 0,
        "--- PASS: TestOne (0.00s)\nok example/pkg 0.001s\n",
    )


def test_passing_package_does_not_mask_an_empty_or_skipped_package():
    outputs = [
        "--- PASS: TestOne (0.00s)\ntesting: warning: no tests to run\nok example/first 0.001s\nok example/second 0.001s\n",
        "--- PASS: TestOne (0.00s)\n    --- SKIP: TestOne/skipped_case (0.00s)\nok example/pkg 0.001s\n",
        "--- PASS: TestOne (0.00s)\nok example/first 0.001s\nok example/second (cached)\n",
        "--- PASS: TestOne (0.00s)\n? example/second [no test files]\nok example/first 0.001s\n",
    ]
    expected = ["no-tests warning", "skipped Go test", "cached Go package", "no test files"]
    for output, message in zip(outputs, expected):
        try:
            runner.validate_step_result("security-matrix-test", 1, "go test ./... -v", 0, output)
        except runner.MatrixError as exc:
            assert message in str(exc)
        else:
            raise AssertionError(f"Go test output containing {message!r} was accepted")


def test_run_step_uses_hermetic_mocked_shell_output():
    result = subprocess.CompletedProcess(args=[], returncode=0, stdout="--- PASS: TestOne\nok example/pkg 0.001s\n")
    with patch.object(runner.subprocess, "run", return_value=result):
        runner.run_step("security-matrix-test", 1, "go test ./pkg -count=1 -v")
