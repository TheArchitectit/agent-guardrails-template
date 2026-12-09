#!/usr/bin/env python3
"""check_scan_exclusions.py - every gitleaks path exclusion needs a manifest entry (NEXT-561).

Assumption (logged in openspec/changes/2026-12-07-digest-followups): the
"pi-extension/ and mcp-server/ scan exclusion" are the `[allowlist].paths`
patterns in .gitleaks.toml. The manifest .guardrails/scan-exclusions.json names
the owning scan and a reason for each pattern.

Fails (exit 1) when: a toml exclusion has no manifest entry; a manifest entry
has no toml exclusion (stale); an entry lacks owning_scan or reason; the toml
has zero path exclusions or the manifest is unreadable (no vacuous pass).
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path


def toml_paths(text: str) -> list[str]:
    m = re.search(r"^paths\s*=\s*\[(.*?)^\]", text, re.S | re.M)
    if not m:
        return []
    body = "\n".join(l for l in m.group(1).splitlines() if not l.strip().startswith("#"))
    return re.findall(r"'''(.*?)'''", body)


def check(repo: Path) -> list[str]:
    errs: list[str] = []
    toml = repo / ".gitleaks.toml"
    man = repo / ".guardrails" / "scan-exclusions.json"
    if not toml.is_file():
        return [f"missing {toml}"]
    paths = toml_paths(toml.read_text(encoding="utf-8"))
    if not paths:
        return ["no [allowlist].paths exclusions parsed from .gitleaks.toml (vacuous)"]
    try:
        entries = json.loads(man.read_text(encoding="utf-8"))["exclusions"]
        by_pat = {e["pattern"]: e for e in entries}
    except (OSError, ValueError, KeyError, TypeError) as exc:
        return [f"unreadable manifest {man}: {exc}"]
    for p in paths:
        if p not in by_pat:
            errs.append(f"exclusion without manifest entry: {p}")
    for p, e in by_pat.items():
        if p not in paths:
            errs.append(f"stale manifest entry (not in .gitleaks.toml): {p}")
        for k in ("owning_scan", "reason"):
            if not str(e.get(k, "")).strip():
                errs.append(f"manifest entry {p} has empty {k}")
    return errs


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", default=".")
    errs = check(Path(ap.parse_args().repo))
    for e in errs:
        print(f"check-scan-exclusions: FAIL {e}", file=sys.stderr)
    if errs:
        return 1
    print("check-scan-exclusions: OK")
    return 0


if __name__ == "__main__":
    sys.exit(main())
