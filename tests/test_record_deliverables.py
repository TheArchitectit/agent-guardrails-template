"""The record-deliverable contracts for the business-readiness family.

Procedure Sec. 4: when the requirement demands a RECORD, the record IS the
product, and its verification is a content-contract control -- not a behavior
demonstration. These tests assert the contract the requirements name: the
revision and scope binding, the evidence classes, the still-open owner
decisions, and the fail-closed acceptance gate. They fail if a record loses
any of those, which is the only way a record deliverable can break.

WEAK-BY-CLASS CALLOUT: this file verifies a record's shape and content. The
runtime behavior the record describes (the rootless image run, the CI receipts)
is exercised elsewhere and is not re-run here; the record does not claim it is.
"""
from __future__ import annotations

import re
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
CLOSEOUT = ("openspec/changes/archive/2026-12-09-assess-business-readiness/"
            "evidence/s4-terminus-closeout-2026-12-09.md")
ACCEPTANCE = ("openspec/changes/archive/2026-12-09-assess-business-readiness/"
              "acceptance-record.md")

SHA = re.compile(r"\b[0-9a-f]{7,40}\b")


def _read(rel: str) -> str:
    path = REPO / rel
    assert path.is_file(), f"the record deliverable is missing: {rel}"
    return path.read_text(encoding="utf-8")


def _flat(text: str) -> str:
    return re.sub(r"\s+", " ", text)


def test_doc_business_readiness_01_revision_and_scope_bound():
    """doc-business-readiness-01 -- the claim is revision and scope bound.

    The closeout names the requirement id and binds the exact revision; the
    acceptance record carries the full claim inventory (source and artifact
    binding, configuration, client surface, use case, deployment profile,
    required controls, evidence class, accepting role) and states the class
    boundary in its own words.
    """
    text = _read(CLOSEOUT)
    assert "doc-business-readiness-01" in text, \
        "the closeout does not name doc-business-readiness-01"
    assert "Exact SHA:" in text and SHA.search(text), \
        "the closeout binds no exact source revision"
    for klass in ("Specified", "Hermetically exercised",
                  "Operationally observed", "Accepted"):
        assert klass in text, f"the evidence class {klass!r} is not recorded"

    record = _flat(_read(ACCEPTANCE))
    assert "Record baseline:" in record and "Current producer worktree source:" in record, \
        "the acceptance record binds no baseline and worktree revision"
    for field in ("source_sha=", "artifact_digest=", "policy-pack=sample-v1",
                  "client=sample-mcp-client", "profile `isolated-staging`",
                  "consumer surface", "required controls",
                  "role `simulated-adopter-service-owner`"):
        assert field in record, \
            f"the claim inventory does not carry {field!r}"
    assert "not runtime, adopter, customer, or production" in record, \
        "the record must not present the replay as runtime or adopter acceptance"


def test_doc_business_readiness_02_owner_decisions_stay_open():
    """doc-business-readiness-02 -- unknown owner decisions remain open.

    Where the owner, environment, or receipt is absent the record says NOT_RUN,
    names the missing role/input, and routes it to that owner. Upstream CI stays
    revision-bound evidence and never becomes adopter acceptance.
    """
    record = _flat(_read(ACCEPTANCE))
    assert "Negative: owner or environment missing" in record, \
        "the missing-owner case is not recorded"
    assert "NOT_RUN" in record, \
        "the missing owner/environment is not labeled NOT_RUN"
    assert "names the absent role/environment" in record, \
        "the record does not name the missing role"
    assert "no production acceptance" in record, \
        "the record does not keep production acceptance open"
    assert "CI evidence stays revision-bound" in record, \
        "upstream CI is not kept at revision-bound evidence"
    assert "does not establish adopter acceptance" in record, \
        "upstream CI is not separated from adopter acceptance"

    closeout = _flat(_read(CLOSEOUT))
    assert "accepted class stays with the owner" in closeout, \
        "the closeout does not keep the accepted class with the owner"
    assert "production readiness remains unaccepted" in closeout, \
        "the closeout does not state that production readiness remains unaccepted"
    assert "owner-queued decisions" in closeout, \
        "the open owner decisions are not enumerated"


def test_gate_enterprise_readiness_01_missing_evidence_blocks():
    """gate-enterprise-readiness-01 -- missing required evidence blocks.

    The record accepts only where every required control has current evidence
    at the declared class and an accountable owner accepted the bounded scope;
    an open, failed, stale, skipped, NOT_RUN or UNPROVEN control is named and
    blocks the claim.
    """
    record = _flat(_read(ACCEPTANCE))
    assert record.count("negative correctly blocks") >= 3, \
        "the negative controls do not each report that they block"
    assert "Keep the use unaccepted and name each missing requirement/owner" in record, \
        "the skipped/unavailable control does not block acceptance"
    assert "open/NOT_RUN" in record, \
        "the open controls are not labeled"
    assert "tag mismatch blocks a release claim" in record, \
        "the stale-artifact case does not block the release claim"
    assert "no exact host hook receipt was supplied" in record, \
        "the advisory-only client case does not stay unqualified"

    closeout = _flat(_read(CLOSEOUT))
    assert "stays unaccepted" in closeout, \
        "the closeout does not keep acceptance blocked"
    assert "until the adopter evidence/owner decisions exist" in closeout, \
        "the closeout does not name what unblocks acceptance"
