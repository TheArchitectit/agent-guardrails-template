#!/usr/bin/env python3
"""regression_report.py — the regression gate's human-readable reports.

Split out of scripts/regression_check.py to keep that gate under DevGate's own
500-line hard limit (the same reason regression_diff/audit/sizes are siblings).
The report strings are the gate's existing output; the 2026-12-17 vendor sync
replaced the status emoji with their ASCII words so the charset gate passes.
"""
from __future__ import annotations

from regression_sizes import format_severity


def print_registry_regression_report(violations: list[dict]) -> None:
    """Report re-added failure-registry patterns with real file:line locations."""
    if not violations:
        return
    print("\n" + "=" * 70)
    print("FAILURE-REGISTRY REGRESSION (a known bug's pattern was re-added)")
    print("=" * 70)
    for v in violations:
        print(f"\n  BLOCKED {format_severity(v['severity'])} - {v['failure_id']} "
              f"at {v['file']}:{v['line']}")
        if v["error_message"]:
            print(f"      Original failure: {v['error_message'][:100]}")
        if v["prevention_rule"]:
            print(f"      Prevention: {v['prevention_rule']}")
        print(f"      Matched pattern: {v['pattern']}")
        print(f"      Added line: {v['added']}")
    print("-" * 70)
    print(f"  {len(violations)} registry regression(s)")
    print("=" * 70)


def print_report(issues: list[dict], verbose: bool = False):
    if not issues:
        print("\nNo potential regressions detected")
        return
    print("\n" + "=" * 70)
    print("REGRESSION CHECK REPORT")
    print("=" * 70)
    for issue in issues:
        file_path = issue["file"]
        print(f"\nFILE {file_path}")
        print("-" * 70)
        for failure in issue["failures"]:
            severity = format_severity(failure.get("severity", "medium"))
            print(f"\n  WARNING {severity} - Known Bug History")
            print(f"      Failure ID: {failure.get('failure_id', 'N/A')}")
            print(f"      Category: {failure.get('category', 'unknown')}")
            print(f"      Previous Error: {failure.get('error_message', 'N/A')[:80]}...")
            print(f"      Prevention: {failure.get('prevention_rule', 'N/A')}")
        for violation in issue["violations"]:
            severity = format_severity(violation.get("severity", "warning"))
            print(f"\n  BLOCKED {severity} - Pattern Violation")
            print(f"      Rule: {violation.get('name', 'Unknown')}")
            print(f"      Message: {violation.get('message', 'N/A')}")
            if violation.get("failure_id"):
                print(f"      Related Failure: {violation['failure_id']}")
            if violation.get("suggestion"):
                print(f"      Suggestion: {violation['suggestion']}")
    print("\n" + "=" * 70)
    print(f"Total files with potential issues: {len(issues)}")
    print("=" * 70)
