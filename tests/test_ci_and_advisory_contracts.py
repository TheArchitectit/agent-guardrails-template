# spec: GITLAB-PYTHON-JOB-DEPENDENCIES-01, GITLAB-PYTHON-JOB-DEPENDENCIES-02, AUDIT-PROPOSAL-TEXT-INTEGRITY-01, JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-01, JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-02, GO-ADVISORY-EVIDENCE-01
"""The CI dependency, proposal-text and advisory-record controls.

  * the GitLab Python jobs install from the tracked manifest and declare their
    test/coverage tools (the manifest is the product here, so the control parses
    it and the jobs that consume it);
  * the audit proposals pass the repository's pinned charset gate;
  * the JavaScript advisory records carry the scan date, the lockfile identity
    and the runtime/dev scope, and every reported entry has a disposition;
  * the Go advisory record binds the reviewed toolchain and states the residual
    module-only findings and the verified scope.
"""
from __future__ import annotations

import hashlib
import re
import subprocess
import sys
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parent.parent
GITLAB = REPO / "ci" / "gitlab-ci.yml"
REQUIREMENTS = REPO / "requirements.txt"
CHECKSUMS = REPO / "CHECKSUMS.sha256"
# The vendored copy IS the pinned gate: the pin bump copies the upstream bytes
# and CHECKSUMS.sha256 records their digest. Reading the vendored copy keeps the
# control runnable in every CI job (the .devgate checkout exists only inside the
# verify-approved-aiggp action); the digest assertion below proves the bytes are
# the reviewed pin, so this is not a weaker gate than the checkout copy.
CHARSET = REPO / "scripts" / "check_charset.py"
JS_EVIDENCE = (REPO / "openspec" / "changes" / "archive"
               / "2026-12-09-audit-javascript-dev-dependencies" / "evidence")
GO_EVIDENCE = (REPO / "openspec" / "audits" / "superseded-changes"
               / "strengthen-repository-qa" / "qa-05-evidence.md")
GOMOD = REPO / "mcp-server" / "go.mod"


def pinned_digest(rel: str) -> str:
    """The reviewed sha256 CHECKSUMS.sha256 records for one vendored path."""
    for line in CHECKSUMS.read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        digest, _, path = line.partition("  ")
        if path.strip() == rel:
            return digest
    raise AssertionError(f"{rel} is not pinned by CHECKSUMS.sha256")


def gitlab() -> dict:
    return yaml.safe_load(GITLAB.read_text(encoding="utf-8"))


def python_jobs() -> dict:
    jobs = {}
    for name, job in gitlab().items():
        if not isinstance(job, dict):
            continue
        image = str(job.get("image", ""))
        if not image.startswith("python"):
            continue
        jobs[name] = job
    return jobs


def test_gitlab_python_jobs_install_from_the_tracked_manifest():
    """GITLAB-PYTHON-JOB-DEPENDENCIES-01 -- tracked manifest, clean checkout."""
    assert REQUIREMENTS.is_file(), "requirements.txt is not tracked in the tree"
    documented = REQUIREMENTS.read_text(encoding="utf-8")
    assert documented.strip(), "the dependency manifest is empty"
    jobs = python_jobs()
    assert jobs, "no GitLab Python job is defined"
    for name, job in jobs.items():
        script = [str(step) for step in job["script"]]
        installs = [s for s in script if "pip install" in s]
        assert installs, f"{name}: no dependency installation step"
        for step in installs:
            assert "-r requirements.txt" in step, (
                f"{name}: installs dependencies outside the tracked manifest: {step}")


def test_gitlab_test_job_declares_its_test_and_coverage_tools():
    """GITLAB-PYTHON-JOB-DEPENDENCIES-02 -- no undeclared runner state."""
    manifest = REQUIREMENTS.read_text(encoding="utf-8")
    for tool in ("pytest", "pytest-cov"):
        assert re.search(rf"^{tool}\b", manifest, re.M), (
            f"{tool} is not declared in the tracked dependency manifest")
    job = gitlab()["test_python"]
    script = " ".join(str(step) for step in job["script"])
    assert "pytest" in script and "--cov" in script, (
        "the test job does not run pytest with coverage")
    assert job["script"][0].endswith("-r requirements.txt"), (
        "the test job must install from the tracked manifest first")
    assert "coverage" in job, "the coverage report contract is not declared"


def test_audit_proposals_pass_the_pinned_charset_gate():
    """AUDIT-PROPOSAL-TEXT-INTEGRITY-01 -- the pinned gate accepts the prose."""
    assert CHARSET.is_file(), "the pinned charset gate is missing from the tree"
    actual = hashlib.sha256(CHARSET.read_bytes()).hexdigest()
    assert actual == pinned_digest("scripts/check_charset.py"), (
        "the vendored charset gate drifted from the reviewed pin in CHECKSUMS.sha256")
    result = subprocess.run([sys.executable, str(CHARSET), "--repo", str(REPO)],
                            capture_output=True, text=True, timeout=600)
    assert result.returncode == 0, (
        "the pinned charset gate rejects the tree (audit proposals included):\n"
        + (result.stdout or result.stderr)[-2000:])
    proposals = list((REPO / "openspec" / "audits").glob("*.md"))
    assert proposals, "no audit proposals were checked"


def test_javascript_advisory_record_has_date_lockfile_and_scope():
    """JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-01 -- dated, scoped, lockfile-bound."""
    record = (JS_EVIDENCE / "2026-12-09" / "audit-dispositions.md").read_text(encoding="utf-8")
    assert re.search(r"\*\*Recorded:\*\*\s*2026-12-09", record), \
        "the record names no scan date"
    assert "Lockfile identity:" in record, "the record names no lockfile identity"
    assert len(re.findall(r"`[0-9a-f]{16}`", record)) >= 4, \
        "the record does not bind the pre/post lockfile digests"
    assert "runtime-only" in record and "development-only" in record, \
        "the record does not separate runtime from development scope"
    dated = list(JS_EVIDENCE.glob("*/audit.md"))
    assert dated, "no dated audit record exists beside the dispositions"


def test_javascript_advisory_dispositions_cover_every_reported_entry():
    """JAVASCRIPT-DEPENDENCY-ADVISORY-REVIEW-02 -- a disposition per entry."""
    record = (JS_EVIDENCE / "2026-12-09" / "audit-dispositions.md").read_text(encoding="utf-8")
    reported = record.split("## The reported entries", 1)[1].split("**The deferral", 1)[0]
    entries = re.findall(r"^\|\s*`([^`]+)`\s*\|", reported, re.M)
    assert entries, "the dispositions table names no reported entry"
    dispositions = re.findall(r"\*\*(FIXED|DEV-ONLY / DEFERRED)\*\*", reported)
    flat = re.sub(r"\s+", " ", record)
    assert len(dispositions) == len(entries), (
        f"{len(entries)} reported entries but {len(dispositions)} dispositions")
    assert "answer every reported entry" in flat, \
        "the record does not state that every entry is dispositioned"
    assert "red state is the recorded expected state" in flat, \
        "the record does not state the residual red state"


def test_go_advisory_record_binds_toolchain_and_residuals():
    """GO-ADVISORY-EVIDENCE-01 -- reviewed toolchain, before/after, residuals."""
    record = GO_EVIDENCE.read_text(encoding="utf-8")
    flat = re.sub(r"\s+", " ", record)
    declared = re.search(r"^go\s+(\S+)", GOMOD.read_text(encoding="utf-8"), re.M)
    assert declared, "go.mod declares no Go toolchain"
    assert declared.group(1) in flat, (
        f"the reviewed Go toolchain {declared.group(1)} is not named")
    assert "before" in record.lower() and "after" in record.lower(), \
        "the record does not compare before and after scans"
    assert "module-only" in record, "the residual module-only findings are not stated"
    assert re.search(r"zero source-reachable findings|0 source-reachable", flat), \
        "the record does not state the source-reachability result"
    assert "database" in flat.lower(), \
        "the record does not bind the vulnerability database snapshot"
