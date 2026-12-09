#!/usr/bin/env python3
"""Fail-closed offline evaluation of PR workflow runner guards.

This checker reads workflow YAML only. It never runs workflow steps or checks
out pull-request code. Unknown GitHub expression syntax, missing conditions,
missing jobs, and unexpected truth values fail closed.
"""
from __future__ import annotations

import ast
import hashlib
import re
import subprocess
from pathlib import Path

import yaml

ROOT = Path(subprocess.check_output(
    ["git", "rev-parse", "--show-toplevel"],
    cwd=Path(__file__).resolve().parent,
    text=True,
).strip())
WORKFLOWS = ROOT / ".github/workflows"
REUSABLE = WORKFLOWS / "guardrails-build.yml"
GUARD = "github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository"
RUNNER_SELECTOR = '${{ fromJSON(vars.CI_RUNNER_LABELS || \'["ubuntu-latest"]\') }}'
MANUAL_CALLS = {
    ("team-validation.yml", "guardrails-build-manual"),
}
OWNER_REPOSITORY = "TheArchitectit/agent-guardrails-template"
CONSUMER_REPOSITORY = "example/consumer"
FORK_REPOSITORY = "example/fork"
PULL_REQUEST_REF = "refs/pull/123/merge"


class Context:
    def __init__(self, event_name: str, repository: str, head_repository: str,
                 *, deleted: bool = False, ref: str = "refs/heads/main",
                 worker_service: str = "guardrails-worker") -> None:
        self.event_name = event_name
        self.repository = repository
        self.head_repository = head_repository
        self.deleted = deleted
        self.ref = ref
        self.worker_service = worker_service


def _evaluate_ast(node: ast.AST) -> bool:
    """Evaluate only Boolean constants, and/or/not; reject all other AST."""
    if isinstance(node, ast.Expression):
        return _evaluate_ast(node.body)
    if isinstance(node, ast.Constant) and isinstance(node.value, bool):
        return node.value
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.Not):
        return not _evaluate_ast(node.operand)
    if isinstance(node, ast.BoolOp) and isinstance(node.op, ast.And):
        values = [_evaluate_ast(value) for value in node.values]
        return all(values)
    if isinstance(node, ast.BoolOp) and isinstance(node.op, ast.Or):
        values = [_evaluate_ast(value) for value in node.values]
        return any(values)
    raise ValueError(f"unsupported Boolean expression node: {type(node).__name__}")


def triggers(doc: dict) -> set[str]:
    raw = doc.get("on", doc.get(True, {}))
    if isinstance(raw, dict):
        return {str(key) for key in raw}
    if isinstance(raw, str):
        return {raw}
    if isinstance(raw, list):
        return {str(item) for item in raw}
    return set()


def evaluate(condition: object, context: Context) -> bool:
    """Substitute reviewed GitHub atoms, then safely evaluate Boolean AST."""
    if not isinstance(condition, str) or not condition.strip():
        raise ValueError("missing job condition")
    expression = " ".join(condition.split())
    atoms = {
        "github.event.pull_request.head.repo.full_name == github.repository":
            context.head_repository == context.repository,
        "github.event_name != 'pull_request'": context.event_name != "pull_request",
        "github.event_name == 'workflow_dispatch'": context.event_name == "workflow_dispatch",
        "github.repository == 'TheArchitectit/agent-guardrails-template'": context.repository == OWNER_REPOSITORY,
        "vars.GUARDRAILS_WORKER_SERVICE != ''": bool(context.worker_service),
        "github.event.deleted": context.deleted,
        "github.ref == 'refs/heads/main'": context.ref == "refs/heads/main",
        "always()": True,
    }
    for atom, value in sorted(atoms.items(), key=lambda item: -len(item[0])):
        expression = expression.replace(atom, str(bool(value)))
    expression = expression.replace("&&", " and ").replace("||", " or ")
    expression = re.sub(r"!(?!=)", " not ", expression)
    try:
        parsed = ast.parse(expression, mode="eval")
    except SyntaxError as exc:
        raise ValueError(f"unrecognized expression syntax: {expression}") from exc
    return _evaluate_ast(parsed)


def yaml_read(path: Path) -> dict:
    doc = yaml.safe_load(path.read_text(encoding="utf-8"))
    if not isinstance(doc, dict) or not isinstance(doc.get("jobs"), dict):
        raise ValueError(f"invalid workflow mapping: {path}")
    return doc


def check_guard(path: Path, job_id: str, job: dict, scope: str) -> list[str]:
    condition = job.get("if")
    relative = path.relative_to(WORKFLOWS)
    if (relative.as_posix(), job_id) in MANUAL_CALLS:
        owner_same = evaluate(condition, Context(
            "pull_request", OWNER_REPOSITORY, OWNER_REPOSITORY,
            ref=PULL_REQUEST_REF,
        ))
        owner_fork = evaluate(condition, Context(
            "pull_request", OWNER_REPOSITORY, FORK_REPOSITORY,
            ref=PULL_REQUEST_REF,
        ))
        consumer_same = evaluate(condition, Context(
            "pull_request", CONSUMER_REPOSITORY, CONSUMER_REPOSITORY,
            ref=PULL_REQUEST_REF,
        ))
        consumer_fork = evaluate(condition, Context(
            "pull_request", CONSUMER_REPOSITORY, FORK_REPOSITORY,
            ref=PULL_REQUEST_REF,
        ))
        push = evaluate(condition, Context(
            "push", OWNER_REPOSITORY, OWNER_REPOSITORY,
            ref="refs/heads/main",
        ))
        manual = evaluate(condition, Context(
            "workflow_dispatch", OWNER_REPOSITORY, OWNER_REPOSITORY,
            ref="refs/heads/main",
        ))
        if owner_same or owner_fork or consumer_same or consumer_fork or push or not manual:
            raise ValueError(
                f"unexpected manual-only eligibility at {relative}:{job_id}: "
                f"{owner_same=} {owner_fork=} {consumer_same=} "
                f"{consumer_fork=} {push=} {manual=}"
            )
        return [
            f"{path.relative_to(ROOT)}:{job_id}", scope, str(condition),
            "false", "false", "false", "false", "false", "true", "PASS",
        ]
    if GUARD not in " ".join(str(condition or "").split()):
        raise ValueError(f"canonical guard missing: {relative}:{job_id}")
    owner_same = evaluate(condition, Context(
        "pull_request", OWNER_REPOSITORY, OWNER_REPOSITORY,
        ref=PULL_REQUEST_REF,
    ))
    owner_fork = evaluate(condition, Context(
        "pull_request", OWNER_REPOSITORY, FORK_REPOSITORY,
        ref=PULL_REQUEST_REF,
    ))
    consumer_same = evaluate(condition, Context(
        "pull_request", CONSUMER_REPOSITORY, CONSUMER_REPOSITORY,
        ref=PULL_REQUEST_REF,
    ))
    consumer_fork = evaluate(condition, Context(
        "pull_request", CONSUMER_REPOSITORY, FORK_REPOSITORY,
        ref=PULL_REQUEST_REF,
    ))
    push = evaluate(condition, Context(
        "push", OWNER_REPOSITORY, OWNER_REPOSITORY,
        ref="refs/heads/main",
    ))
    if job.get("runs-on") is not None and job.get("runs-on") != RUNNER_SELECTOR:
        raise ValueError(f"runner selector changed at {relative}:{job_id}")
    if owner_fork or consumer_fork or not owner_same or not consumer_same or not push:
        raise ValueError(
            f"unexpected guard results at {relative}:{job_id}: "
            f"{owner_same=} {owner_fork=} {consumer_same=} "
            f"{consumer_fork=} {push=}"
        )
    return [
        f"{path.relative_to(ROOT)}:{job_id}", scope, str(condition),
        "true", "false", "true", "false", "true", "n/a", "PASS",
    ]


def verify_evaluator_rejects_hidden_unknowns() -> None:
    """Ensure boolean short-circuit cannot hide unsupported expression nodes."""
    for expression in ("True or unknown()", "False and unknown()"):
        parsed = ast.parse(expression, mode="eval")
        try:
            _evaluate_ast(parsed)
        except ValueError:
            continue
        raise ValueError(f"evaluator accepted unsupported short-circuited branch: {expression}")


def main() -> None:
    verify_evaluator_rejects_hidden_unknowns()
    rows: list[list[str]] = []
    pr_files = 0
    reusable_doc = yaml_read(REUSABLE)
    called_job = reusable_doc["jobs"].get("isolated-build")
    if not isinstance(called_job, dict) or "runs-on" not in called_job:
        raise ValueError("reusable isolated-build job or runner selector missing")
    workflow_paths = sorted(p for p in WORKFLOWS.iterdir() if p.suffix in (".yml", ".yaml"))
    for path in workflow_paths:
        doc = yaml_read(path)
        if "pull_request" not in triggers(doc):
            continue
        pr_files += 1
        for job_id, job in doc["jobs"].items():
            if not isinstance(job, dict):
                raise ValueError(f"malformed job at {path}:{job_id}")
            if (path.name, job_id) in MANUAL_CALLS and "workflow_dispatch" not in triggers(doc):
                raise ValueError(f"manual-only job lacks workflow_dispatch trigger: {path.name}:{job_id}")
            scope = "manual dispatch only" if (path.name, job_id) in MANUAL_CALLS else (
                "reusable caller (no runner assignment)" if "uses" in job else
                "private-capable selector" if "CI_RUNNER_LABELS" in str(job.get("runs-on", "")) else
                "declared runner"
            )
            rows.append(check_guard(path, job_id, job, scope))

    # Evaluate the reusable worker job too: the caller's guard is not a
    # substitute for a guard on the called job before its runner is assigned.
    caller_doc = yaml_read(WORKFLOWS / "guardrails-build-call.yml")
    caller = caller_doc["jobs"].get("isolated-build")
    if not isinstance(caller, dict) or "uses" not in caller:
        raise ValueError("reusable caller job missing")
    match = re.fullmatch(
        r"TheArchitectit/agent-guardrails-template/(\.github/workflows/guardrails-build\.yml)@([0-9a-f]{40})",
        str(caller["uses"]),
    )
    if not match:
        raise ValueError("reusable caller is not pinned to the expected owner/path/immutable SHA")
    pinned_path, pinned_sha = match.groups()
    pinned_bytes = subprocess.check_output(
        ["git", "show", f"{pinned_sha}:{pinned_path}"], cwd=ROOT
    )
    pinned_blob_sha256 = hashlib.sha256(pinned_bytes).hexdigest()
    working_tree_sha256 = hashlib.sha256((ROOT / pinned_path).read_bytes()).hexdigest()
    pinned_doc = yaml.safe_load(pinned_bytes)
    if not isinstance(pinned_doc, dict) or not isinstance(pinned_doc.get("jobs"), dict):
        raise ValueError("pinned reusable workflow is malformed")
    pinned_job = pinned_doc["jobs"].get("isolated-build")
    if not isinstance(pinned_job, dict) or "runs-on" not in pinned_job:
        raise ValueError("pinned reusable isolated-build job/runner missing")
    rows.append(check_guard(REUSABLE, "isolated-build (working-tree called job)", called_job, "private-capable selector"))
    rows.append(check_guard(ROOT / pinned_path, f"isolated-build (called at {pinned_sha[:12]})", pinned_job, "pinned reusable target; private-capable selector"))

    if pr_files == 0 or not rows:
        raise ValueError("vacuous matrix: no PR workflows/jobs found")

    sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    manifest = "\n".join(
        f"{path.relative_to(ROOT)}:{hashlib.sha256(path.read_bytes()).hexdigest()}"
        for path in workflow_paths
    )
    print("# Offline foreign-head runner-guard matrix\n")
    print(f"Checked-out source: `{sha}`. Static/offline expression evaluation only; no workflow step or pull-request code was run. Synthetic pull-request contexts use `event_name=pull_request`, ref `{PULL_REQUEST_REF}`, and same-repository or foreign-head repository identities. A configured worker service is assumed for consumer eligibility.\n")
    print("| Workflow/job | Runner scope | Guard expression | Owner same-repo PR | Owner foreign-head PR | Consumer same-repo PR | Consumer foreign-head PR | Trusted push | Manual-only workflow_dispatch | Result |")
    print("|---|---|---|---|---|---|---|---|---|---|")
    for row in rows:
        escaped = [field.replace("|", "&#124;").replace("`", "&#96;") for field in row]
        print(f"| `{escaped[0]}` | {escaped[1]} | `{escaped[2]}` | {escaped[3]} | {escaped[4]} | {escaped[5]} | {escaped[6]} | {escaped[7]} | {escaped[8]} | {escaped[9]} |")
    print(f"\nMatrix rows: {len(rows)} (including all PR-triggered workflow jobs, the working-tree reusable callee, and the immutable pinned callee); PR-triggered workflow files scanned: {pr_files}. The evaluator substitutes only reviewed context atoms, then permits only Boolean constants and `and`/`or`/`not` AST nodes. It validates every Boolean operand, including branches that normal short-circuit evaluation would skip, never executes expression text, and aborts on unsupported syntax, missing guards, missing jobs, or unexpected decisions. The designated manual-only call is checked as ineligible on both owner and consumer PR contexts, and on trusted push; its workflow must declare `workflow_dispatch` and its job condition must be eligible on that event.\n")
    print(f"Workflow path/content manifest SHA-256: `{hashlib.sha256(manifest.encode()).hexdigest()}`.\n")
    print(f"Pinned reusable target: `TheArchitectit/agent-guardrails-template/{pinned_path}@{pinned_sha}` (workflow bytes SHA-256 `{pinned_blob_sha256}`). Working-tree target bytes SHA-256 `{working_tree_sha256}`. Both targets are evaluated as separate rows.\n")
    print("This is not evidence of a live fork event or GitHub runner assignment. The trusted direct-push and R19-13 regression receipts are recorded separately.")


if __name__ == "__main__":
    main()
