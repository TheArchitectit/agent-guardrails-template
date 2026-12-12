# spec: CI-ENVIRONMENT-PARITY-01
from pathlib import Path
import json
import os
import shlex
import shutil
import subprocess
import sys
import tempfile


SCRIPT = Path(__file__).parents[1] / "scripts" / "run_local_security_credential_issuance.sh"
RECEIPT_CHECKER = Path(__file__).parents[1] / "scripts" / "check_credential_issuance_json.py"
WORKFLOW = Path(__file__).parents[1] / ".github" / "workflows" / "team-validation.yml"
AUTH_PACKAGE = "github.com/thearchitectit/guardrail-mcp/internal/auth"

EXPECTED = [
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
]


def test_local_credential_issuance_script_preserves_source_test_selector_and_guards():
    script = SCRIPT.read_text(encoding="utf-8")
    workflow = WORKFLOW.read_text(encoding="utf-8")
    selector = (
        "TestIssuedCredentialResolvesThroughTheRealRegistry|"
        "TestIssuedRecordCarriesNoSecret|TestIssueRefusesUnknownRoleAndEmptyScopes|"
        "TestIssueRefusesInvalidValidity|TestGenerateCredentialSecretIsRandomAndSized|"
        "TestRegistryFileRoundTripIsServerLoadable|TestWriteRegistryFileRefusesInvalidSet|"
        "TestWriteRegistryFileRefusesSymlink|TestRevokeInFileDeniesOnReload|"
        "TestLoadRegistryFileRefusesLooseMode"
    )
    assert selector in script
    assert "check_credential_issuance_json.py" in script
    assert "go build -o \"$tmp_dir/credctl\" ./cmd/credctl" in script
    assert "list --registry /nonexistent.json" in script
    assert "credctl exposes a secret-bearing argv flag" in script
    assert r"grep -Eq '(^|[[:space:]])--?(secret|password|key)([[:space:]=]|$)'" in script


def test_hosted_credential_issuance_job_calls_the_same_runner_and_keeps_guards():
    workflow = WORKFLOW.read_text(encoding="utf-8")
    block = workflow[workflow.index("security-matrix-credential-issuance:"):]
    block = block[:block.index("  # R19-04:")]
    assert "if: github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository" in block
    assert "runs-on: ${{ fromJSON(vars.CI_RUNNER_LABELS || '[\"ubuntu-latest\"]') }}" in block
    assert "uses: actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff" in block
    assert "go-version-file: mcp-server/go.mod" in block
    assert "run: bash scripts/run_local_security_credential_issuance.sh" in block


def test_local_credential_issuance_script_fails_closed_without_go():
    script = SCRIPT.read_text(encoding="utf-8")
    assert 'command -v go >/dev/null 2>&1 || {' in script
    assert 'exit 2' in script


def test_structured_receipt_checker_rejects_empty_skipped_cached_and_partial_runs():
    full_pass = [{"Action": "pass", "Package": AUTH_PACKAGE, "Test": name} for name in EXPECTED]
    cases = [
        full_pass[:-1],
        full_pass + [{"Action": "skip", "Package": AUTH_PACKAGE, "Test": EXPECTED[-1]}],
        [dict(event, Cached=True) for event in full_pass],
        [dict(event, Package="unrelated/package") for event in full_pass],
    ]
    with tempfile.TemporaryDirectory() as directory:
        for events in cases:
            receipt = Path(directory) / "receipt.jsonl"
            receipt.write_text("\n".join(json.dumps(event) for event in events) + "\n", encoding="utf-8")
            result = subprocess.run([sys.executable, str(RECEIPT_CHECKER), str(receipt)],
                                    capture_output=True, text=True, check=False)
            assert result.returncode == 1
            assert "complete ten-test pass" in result.stderr


def test_structured_receipt_checker_accepts_exact_uncached_ten_test_pass():
    with tempfile.TemporaryDirectory() as directory:
        receipt = Path(directory) / "receipt.jsonl"
        receipt.write_text("\n".join(json.dumps({"Action": "pass", "Package": AUTH_PACKAGE, "Test": name}) for name in EXPECTED) + "\n", encoding="utf-8")
        result = subprocess.run([sys.executable, str(RECEIPT_CHECKER), str(receipt)],
                                capture_output=True, text=True, check=False)
        assert result.returncode == 0
        assert "10 named" in result.stdout
        verified = [line for line in result.stdout.splitlines() if line.startswith("CREDENTIAL_TEST_PASS ")]
        assert verified == [f"CREDENTIAL_TEST_PASS {AUTH_PACKAGE} {name}" for name in EXPECTED]


def test_shell_runner_end_to_end_rejects_false_green_cli_and_receipt_controls():
    bash = str(Path(os.environ.get("ProgramFiles", "")) / "Git" / "bin" / "bash.exe")
    if not Path(bash).is_file():
        bash = shutil.which("bash") or ""
    if not Path(bash).is_file():
        import pytest
        pytest.skip("Git Bash is unavailable")
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        fake_bin = root / "bin"
        fake_bin.mkdir()
        names = "\n".join(json.dumps({"Action": "pass", "Package": AUTH_PACKAGE, "Test": name}) for name in EXPECTED)
        fake_go = f'''#!/bin/sh
if [ "$1" = test ]; then
  case "${{MOCK_MODE:-positive}}" in
    empty_receipt) printf '{{"Action":"pass","Package":"internal/auth"}}\\n' ;;
    *) printf '%s\\n' {shlex.quote(names)} ;;
  esac
  exit 0
fi
if [ "$1" = build ]; then
  out=
  while [ "$#" -gt 0 ]; do
    if [ "$1" = -o ]; then out=$2; shift 2; else shift; fi
  done
  cat > "$out" <<'EOF'
#!/bin/sh
if [ "$1" = list ]; then
  if [ "${{MOCK_MODE:-positive}}" = no_key_failure ]; then echo "unexpected registry failure" >&2; exit 1; fi
  echo "credctl: no verifier key: pass --verifier-key-file or set CREDENTIAL_VERIFIER_KEY" >&2
  exit 1
fi
if [ "$1" = issue ] && [ "$2" = --help ]; then
  if [ "${{MOCK_MODE:-positive}}" = empty_help ]; then exit 2; fi
  if [ "${{MOCK_MODE:-positive}}" = unexpected_key ]; then
    echo "Usage of issue:"; echo "  -secret-out string"
    echo "  -verifier-key-file string"; echo "  --key"
  else
    echo "Usage of issue:"; echo "  -secret-out string"
    echo "  -verifier-key-file string"
  fi
  if [ "${{MOCK_MODE:-positive}}" = wrong_help_exit ]; then exit 0; fi
  exit 2
fi
exit 2
EOF
  chmod +x "$out"
  exit 0
fi
exit 2
'''
        (fake_bin / "go").write_text(fake_go, encoding="utf-8")
        (fake_bin / "go").chmod(0o755)
        real_python = shlex.quote(str(Path(sys.executable).resolve()).replace("\\", "/"))
        python_shim = f'''#!/bin/sh
if [ "${{MOCK_MODE:-positive}}" = missing_checker ] && echo "$*" | grep -q check_credential_issuance_json.py; then exit 127; fi
exec {real_python} "$@"
'''
        (fake_bin / "python3").write_text(python_shim, encoding="utf-8")
        (fake_bin / "python3").chmod(0o755)
        path = ":".join((str(fake_bin).replace("\\", "/"), "/usr/bin", "/bin", "/ucrt64/bin"))
        for mode, expected in (("positive", 0), ("missing_checker", 127),
                               ("wrong_help_exit", 1), ("empty_help", 1),
                               ("unexpected_key", 1), ("no_key_failure", 1),
                               ("empty_receipt", 1)):
            env = {**os.environ, "PATH": path, "MOCK_MODE": mode}
            result = subprocess.run([bash, str(SCRIPT)], cwd=SCRIPT.parents[1],
                                    env=env, capture_output=True, text=True, check=False)
            assert (result.returncode == expected or (expected == 127 and result.returncode != 0)), (mode, result.stdout, result.stderr)
