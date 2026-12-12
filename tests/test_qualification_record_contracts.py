# spec: MULTI-INSTANCE-REVOCATION-EVIDENCE-01, OPERATIONAL-RECOVERY-REHEARSAL-01
"""The operator-record controls for the revocation drill and the recovery rehearsal.

Procedure Sec. 4 (RECORD-DELIVERABLE): the record IS the product for these two
requirements — a rollout's revocation bound and its recovery rehearsal exist
only as the recorded observation. The control asserts the record carries the
fields that make the claim reviewable (revision, topology, measured bound,
observed outcome, residuals). It fails when a record loses them.
"""
from __future__ import annotations

import re
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
OPS03 = (REPO / "openspec" / "changes" / "archive"
         / "2026-12-09-ops03-verify-multi-instance-revocation" / "evidence"
         / "multi-instance-revocation-2026-12-09.md")
OPS04 = (REPO / "openspec" / "changes" / "archive"
         / "2026-12-09-ops04-rehearse-operational-recovery" / "evidence"
         / "operational-recovery-2026-12-09.md")


def flat(path: Path) -> str:
    assert path.is_file(), f"the record deliverable is missing: {path}"
    return re.sub(r"\s+", " ", path.read_text(encoding="utf-8"))


def test_multi_instance_revocation_record_names_topology_and_bound():
    """MULTI-INSTANCE-REVOCATION-EVIDENCE-01 -- the bound is recorded, not implied."""
    text = flat(OPS03)
    assert "MULTI-INSTANCE-REVOCATION-EVIDENCE-01" in text, \
        "the record does not name its requirement"
    assert "2026-12-09" in text and "lab-host-4" in text, \
        "the record names no date/host for the drill"
    assert "two serving instances" in text, "the replica topology is not recorded"
    assert "failover path" in text.lower(), "the failover path is not recorded"
    assert re.search(r"measured bound.*?12s", text), \
        "the measured propagation bound is not recorded"
    assert "A=401 B=401" in text, "the observed denial on both instances is missing"
    assert "synthetic" in text.lower(), \
        "the record does not state that only synthetic credentials were used"


def test_recovery_rehearsal_record_names_objectives_and_outcomes():
    """OPERATIONAL-RECOVERY-REHEARSAL-01 -- objectives and observed outcomes."""
    text = flat(OPS04)
    assert "OPERATIONAL-RECOVERY-REHEARSAL-01" in text, \
        "the record does not name its requirement"
    assert "2026-12-09" in text and "lab-host-4" in text, \
        "the record names no date/host for the rehearsal"
    for objective in ("migrations", "readiness", "drain", "backup", "restore",
                      "recovery"):
        assert objective in text.lower(), f"the recovery objective {objective!r} is missing"
    assert "19/19" in text, "the migrated ledger count is not recorded"
    assert re.search(r"READY at t\+1s", text), "the readiness outcome is not measured"
    assert "no gaps found" in text.lower() or "gaps" in text.lower(), \
        "the record states no gap outcome"
    assert "teardown" in text.lower(), "the teardown is not recorded"
