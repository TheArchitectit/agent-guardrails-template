# spec: DOCS-HYGIENE-FLEET-IDS-01
"""Entry-point docs carry no live fleet identifiers.

The 2026-12-15 fleet README/host audit (queue24, S1) found that the public
entry-point prose named the CI host, the per-build worker hosts and the
registered runner label. Those are operational details of a private fleet:
they belong in the private infrastructure repository, not in a document a
reader of this repository can copy.

This control keeps the S1 surface clean. It scopes to the entry-point
documents only -- root README, the CI guides, the live platform inventory,
the navigation map, the sprint plans and the deployment guide. Archives,
release notes, specs and qualification evidence are historical records and
are deliberately out of scope: genericising a record is not a fix, it only
makes the record wrong.

DOCS-HYGIENE-FLEET-IDS-01 -- an entry-point doc names no fleet host, runner
label, account home or private address. The replacement vocabulary is the
one the audit defines: `CI-HOST`, `host-N`, `self-hosted-runner`, `ci-user`,
`$HOME`, and RFC 5737 documentation addresses.
"""
from __future__ import annotations

import re
from pathlib import Path

import pytest

REPO = Path(__file__).resolve().parent.parent

S1_SURFACES = (
    "README.md",
    "index-map.md",
    "docs/platform-current-state.md",
    "docs/ci/workflows.md",
    "docs/ci/local-validation.md",
    "docs/ci/guardrails-per-build-worker.md",
    "docs/sprints/plans/README.md",
    "docs/sprints/plans/active-platform-compatibility.md",
    "mcp-server/deployment-guide.md",
)

# CI host label, fleet node aliases, workstation aliases, runner labels.
FLEET_IDENTIFIERS = re.compile(
    r"\bucs0\d\b"          # CI host label
    r"|\bguardrails-ucs\d+\b"
    r"|\bucs\d+-guardrails\b"
    r"|\bai0\d\b"          # fleet node alias
    r"|\bdell-u\d\b"
    r"|\bkiosk\d+\b",
    re.IGNORECASE,
)

# Tailscale CGNAT (100.64.0.0/10) and RFC 1918. Documentation ranges
# (192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24) are the intended output of
# the scrub, so they never match here.
PRIVATE_ADDRESS = re.compile(
    r"\b100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d{1,3}\.\d{1,3}\b"
    r"|\b10\.(?!(?:42|0)\.)\d{1,3}\.\d{1,3}\.\d{1,3}\b"
    r"|\b192\.168\.(?!1\.1\b)\d{1,3}\.\d{1,3}\b"
    r"|\b172\.(?:1[6-9]|2\d|3[01])\.\d{1,3}\.\d{1,3}\b"
)

POSIX_HOME = re.compile(r"/home/(?!ci-user\b|<user>|runner\b)[a-z][\w.-]*")


def _s1_texts() -> list[tuple[str, str]]:
    texts = []
    for rel in S1_SURFACES:
        path = REPO / rel
        assert path.is_file(), f"the S1 entry-point doc is missing: {rel}"
        texts.append((rel, path.read_text(encoding="utf-8")))
    return texts


@pytest.mark.parametrize("rel", S1_SURFACES)
def test_entry_point_doc_names_no_fleet_identifier(rel: str):
    """DOCS-HYGIENE-FLEET-IDS-01 -- no CI host, node or runner label."""
    for lineno, line in enumerate((REPO / rel).read_text(encoding="utf-8").splitlines(), 1):
        match = FLEET_IDENTIFIERS.search(line)
        assert match is None, (
            f"{rel}:{lineno} names the live fleet identifier {match.group(0)!r}; "
            "use CI-HOST, host-N or self-hosted-runner "
            "(DOCS-HYGIENE-FLEET-IDS-01)"
        )


@pytest.mark.parametrize("rel", S1_SURFACES)
def test_entry_point_doc_carries_no_private_address_or_account_home(rel: str):
    """DOCS-HYGIENE-FLEET-IDS-01 -- no tailnet/RFC1918 address, no /home/<user>."""
    for lineno, line in enumerate((REPO / rel).read_text(encoding="utf-8").splitlines(), 1):
        for pattern, hint in ((PRIVATE_ADDRESS, "an RFC 5737 documentation address"),
                              (POSIX_HOME, "$HOME or /home/ci-user")):
            match = pattern.search(line)
            assert match is None, (
                f"{rel}:{lineno} publishes {match.group(0)!r}; use {hint} "
                "(DOCS-HYGIENE-FLEET-IDS-01)"
            )


def test_entry_point_docs_use_the_audit_replacement_vocabulary():
    """DOCS-HYGIENE-FLEET-IDS-01 -- the scrubbed docs still say what runs where."""
    readme = (REPO / "README.md").read_text(encoding="utf-8")
    assert "CI-HOST" in readme, \
        "the root README no longer places the CI runner"
    assert "self-hosted runner" in readme, \
        "the root README no longer says the lab runs a self-hosted runner"

    worker = (REPO / "docs/ci/guardrails-per-build-worker.md").read_text(encoding="utf-8")
    assert "CI-HOST" in worker and "self-hosted runner" in worker, \
        "the per-build worker guide lost the runner and worker vocabulary"
    assert "certificate-pinned TLS" in worker, \
        "genericising the host removed the transport control"


def test_hygiene_control_fires_on_a_planted_identifier(tmp_path: Path):
    """DOCS-HYGIENE-FLEET-IDS-01 -- red on drift, not vacuously green."""
    planted = "The job runs on CI-HOST-A with the guardrails-ci-host-a label at 100.99.118.7."
    assert FLEET_IDENTIFIERS.search(planted) is not None
    assert PRIVATE_ADDRESS.search(planted) is not None
    assert POSIX_HOME.search("checkout at /home/example-person/repo") is not None
    # The documented replacements stay green.
    safe = "Runs on CI-HOST, on host-5, with self-hosted-runner at 192.0.2.10."
    assert FLEET_IDENTIFIERS.search(safe) is None
    assert PRIVATE_ADDRESS.search(safe) is None
    assert POSIX_HOME.search("checkout at $HOME/repo") is None
