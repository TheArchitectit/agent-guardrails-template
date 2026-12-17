"""Every job that runs the suite inventory's setup commands provisions Node.

The root tests suite declares an `npm ci` for the VS Code extension, so a job
that evals the declared `setup_command` needs a working npm on PATH whatever
lane the shared runner pool assigns. Run 50154171712 showed a lane whose
runner-bundled npm shim was broken (`Cannot find module '../lib/cli.js'` from
`externals/*/node20/bin/npm`): `npm ci` failed before any test ran. The
job-level `actions/setup-node` step is what makes the prerequisite
lane-independent, so this control reads the workflows that execute the
inventory and requires that step ahead of it.
"""
from __future__ import annotations

import json
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parent.parent
WORKFLOWS = (
    REPO / ".github" / "workflows" / "team-validation.yml",
    REPO / ".github" / "workflows" / "team-validation-fleet.yml",
)
INVENTORY = REPO / ".guardrails" / "python-test-floor.json"
SETUP_NODE = "actions/setup-node@"
INVENTORY_REFERENCE = ".guardrails/python-test-floor.json"


def _steps(job: dict) -> list:
    return list(job.get("steps") or [])


def _inventory_step_index(job: dict):
    """Index of the first step that evals the suite inventory, or None."""
    for index, step in enumerate(_steps(job)):
        run = step.get("run")
        if isinstance(run, str) and INVENTORY_REFERENCE in run:
            return index
    return None


def _node_step_index(job: dict):
    """Index of the first actions/setup-node step, or None."""
    for index, step in enumerate(_steps(job)):
        if str(step.get("uses", "")).startswith(SETUP_NODE):
            return index
    return None


def _suite_setup_jobs(workflow: dict) -> dict:
    jobs = workflow.get("jobs") or {}
    return {
        name: job for name, job in jobs.items()
        if isinstance(job, dict) and _inventory_step_index(job) is not None
    }


def test_the_inventory_declares_the_npm_prerequisite():
    """The control is non-vacuous only while a suite actually needs npm."""
    inventory = json.loads(INVENTORY.read_text(encoding="utf-8"))
    setup_commands = [
        str(suite.get("setup_command", ""))
        for suite in inventory.get("suites", [])
    ]
    assert any("npm ci" in command for command in setup_commands), (
        "no declared suite setup command runs npm ci; this control would be vacuous")


def test_every_suite_setup_job_provisions_node_before_the_inventory_step():
    found = 0
    for path in WORKFLOWS:
        workflow = yaml.safe_load(path.read_text(encoding="utf-8"))
        for name, job in _suite_setup_jobs(workflow).items():
            found += 1
            inventory_index = _inventory_step_index(job)
            node_index = _node_step_index(job)
            assert node_index is not None, (
                f"{path.name}:{name} evals the suite inventory but never provisions "
                f"Node; the root suite's npm ci depends on a working npm that the "
                f"runner-bundled shim may not provide")
            assert node_index < inventory_index, (
                f"{path.name}:{name} provisions Node after the suite inventory step; "
                f"the setup_command runs before that PATH is established")
    assert found >= 3, (
        f"only {found} suite-inventory jobs found; the Team Validation and Trusted "
        f"Main Validation consumers vanished from the scan")


def test_the_control_flags_a_job_without_setup_node():
    """Red-on-drift: the detector must fail a job shaped like the regression."""
    without_node = {
        "jobs": {
            "no-node": {
                "steps": [
                    {"run": f'eval "$setup_cmd"  # {INVENTORY_REFERENCE}'},
                ],
            },
        },
    }
    with_node_after = {
        "jobs": {
            "node-too-late": {
                "steps": [
                    {"run": f'eval "$setup_cmd"  # {INVENTORY_REFERENCE}'},
                    {"uses": f"{SETUP_NODE}49933ea5288caeca8642d1e84afbd3f7d6820020"},
                ],
            },
        },
    }
    with_node = {
        "jobs": {
            "provisioned": {
                "steps": [
                    {"uses": f"{SETUP_NODE}49933ea5288caeca8642d1e84afbd3f7d6820020"},
                    {"run": f'eval "$setup_cmd"  # {INVENTORY_REFERENCE}'},
                ],
            },
        },
    }

    assert _node_step_index(_suite_setup_jobs(without_node)["no-node"]) is None
    late_index = _node_step_index(_suite_setup_jobs(with_node_after)["node-too-late"])
    late_inventory = _inventory_step_index(
        _suite_setup_jobs(with_node_after)["node-too-late"])
    assert late_index is not None and late_index > late_inventory
    early_index = _node_step_index(_suite_setup_jobs(with_node)["provisioned"])
    early_inventory = _inventory_step_index(_suite_setup_jobs(with_node)["provisioned"])
    assert early_index is not None and early_index < early_inventory
