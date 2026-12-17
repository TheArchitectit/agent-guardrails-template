#!/usr/bin/env python3
# // spec: REGRESSION-GUARD-COMMITTED-DIFF-01
"""regression_ci_range.py — CI event-range resolution for the regression gate.

Split out of scripts/regression_check.py to keep that gate under DevGate's own
500-line hard limit (the same reason regression_diff/audit/sizes are siblings).
REGRESSION-GUARD-COMMITTED-DIFF-01 requires the guard to fail closed on
missing/unresolvable revisions, shallow history, an ambiguous merge base, an
empty range, and a push base that is not an ancestor of head. The upstream
split-module rewrite this repository vendored on 2026-12-17 dropped those
guards; this module restores them on top of the injected git runner.
"""
from __future__ import annotations

from typing import Callable

RunGit = Callable[[list[str]], tuple[int, str, str]]


def resolve_ci_range(run_git: RunGit, base: str | None, head: str | None,
                     merge_base: bool = False) -> tuple[str, str]:
    """Resolve and validate the CI comparison endpoints to full commit IDs.

    Returns (range_base, head_commit). Raises ValueError, naming the cause,
    when the endpoints cannot be trusted: both revisions are required; each
    must resolve to a commit; shallow history fails because the merge base
    cannot be verified; PR mode requires exactly one common ancestor; push
    mode requires base to be an ancestor of head.
    """
    if not base or not head:
        raise ValueError("both --base and --head are required for a CI range")
    revisions = []
    for revision in (base, head):
        rc, stdout, stderr = run_git(
            ["rev-parse", "--verify", "--end-of-options", f"{revision}^{{commit}}"]
        )
        if rc != 0:
            raise ValueError(f"CI range revision {revision!r} is unavailable: "
                             f"{stderr.strip()}")
        revisions.append(stdout.strip())
    base_commit, head_commit = revisions
    rc, stdout, _ = run_git(["rev-parse", "--is-shallow-repository"])
    if rc != 0 or stdout.strip() == "true":
        raise ValueError("CI range history is shallow or cannot be verified completely")
    if merge_base:
        rc, stdout, stderr = run_git(
            ["merge-base", "--all", base_commit, head_commit])
        common_bases = stdout.split()
        if rc != 0 or len(common_bases) != 1:
            detail = stderr.strip() or f"expected one common ancestor, found {len(common_bases)}"
            raise ValueError(f"CI PR range {base}..{head} has missing or ambiguous "
                             f"history: {detail}")
        return common_bases[0], head_commit
    rc, _, stderr = run_git(
        ["merge-base", "--is-ancestor", base_commit, head_commit])
    if rc != 0:
        detail = "base is not an ancestor of head" if rc == 1 else stderr.strip()
        raise ValueError(f"CI range {base}..{head} is incomplete or invalid: {detail}")
    return base_commit, head_commit
