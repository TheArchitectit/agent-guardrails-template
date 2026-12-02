#!/usr/bin/env python3
"""Reject incomplete, skipped, cached, or unrelated Go test receipts."""

import json
import sys


EXPECTED = (
    "TestIssuedCredentialResolvesThroughTheRealRegistry",
    "TestIssuedRecordCarriesNoSecret",
    "TestIssueRefusesUnknownRoleAndEmptyScopes",
    "TestIssueRefusesInvalidValidity",
    "TestGenerateCredentialSecretIsRandomAndSized",
    "TestRegistryFileRoundTripIsServerLoadable",
    "TestWriteRegistryFileRefusesInvalidSet",
    "TestWriteRegistryFileRefusesSymlink",
    "TestRevokeInFileDeniesOnReload",
    "TestLoadRegistryFileRefusesLooseMode",
)


def main(path):
    passed = set()
    problems = []
    with open(path, encoding="utf-8") as stream:
        for line in stream:
            event = json.loads(line)
            name = event.get("Test")
            if event.get("Package") != "github.com/thearchitectit/guardrail-mcp/internal/auth" or name not in EXPECTED:
                continue
            if event.get("Cached"):
                problems.append(f"cached result: {name}")
            if event.get("Action") == "pass":
                passed.add(name)
            elif event.get("Action") in {"fail", "skip"}:
                problems.append(f"{event['Action']} result: {name}")
    missing = set(EXPECTED) - passed
    if missing:
        problems.append("missing test results: " + ", ".join(sorted(missing)))
    if problems:
        print("error: structured credential issuance receipt is not a complete ten-test pass", file=sys.stderr)
        print("\n".join(problems), file=sys.stderr)
        return 1
    package = "github.com/thearchitectit/guardrail-mcp/internal/auth"
    for name in EXPECTED:
        print(f"CREDENTIAL_TEST_PASS {package} {name}")
    print(f"PASS: {len(passed)} named credential issuance tests")
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print(f"usage: {sys.argv[0]} RECEIPT.jsonl", file=sys.stderr)
        raise SystemExit(2)
    raise SystemExit(main(sys.argv[1]))
