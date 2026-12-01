#!/usr/bin/env bash
# Reproduce team-validation.yml's security-matrix-credential-issuance row.
# This is deterministic and non-publishing; it creates only a disposable
# credctl binary under the system temporary directory.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || {
  echo "error: run this command from inside a Git checkout" >&2
  exit 2
}
cd "$repo_root/mcp-server"

command -v go >/dev/null 2>&1 || {
  echo "error: missing Go; install the version declared by mcp-server/go.mod" >&2
  exit 2
}
command -v python3 >/dev/null 2>&1 || {
  echo "error: missing python3; it verifies the structured Go test receipt" >&2
  exit 2
}

tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/guardrails-credctl.XXXXXX")"
trap 'rm -rf -- "$tmp_dir"' EXIT

test_json="$tmp_dir/auth-tests.jsonl"
go test -json ./internal/auth \
  -run '^(TestIssuedCredentialResolvesThroughTheRealRegistry|TestIssuedRecordCarriesNoSecret|TestIssueRefusesUnknownRoleAndEmptyScopes|TestIssueRefusesInvalidValidity|TestGenerateCredentialSecretIsRandomAndSized|TestRegistryFileRoundTripIsServerLoadable|TestWriteRegistryFileRefusesInvalidSet|TestWriteRegistryFileRefusesSymlink|TestRevokeInFileDeniesOnReload|TestLoadRegistryFileRefusesLooseMode)$' \
  -count=1 >"$test_json"
python3 "$repo_root/scripts/check_credential_issuance_json.py" "$test_json"

go build -o "$tmp_dir/credctl" ./cmd/credctl

unset CREDENTIAL_VERIFIER_KEY CREDENTIAL_VERIFIER_KEY_FILE
set +e
"$tmp_dir/credctl" list --registry /nonexistent.json >"$tmp_dir/list.out" 2>&1
list_rc=$?
set -e
if [[ "$list_rc" -ne 1 ]] || ! grep -Fxq 'credctl: no verifier key: pass --verifier-key-file or set CREDENTIAL_VERIFIER_KEY' "$tmp_dir/list.out"; then
  echo "error: credctl did not report the required missing verifier key" >&2
  exit 1
fi

set +e
"$tmp_dir/credctl" issue --help >"$tmp_dir/help.out" 2>&1
help_rc=$?
set -e
if [[ "$help_rc" -ne 2 ]] || ! grep -Fxq 'Usage of issue:' "$tmp_dir/help.out" || \
   ! grep -Eq '^  -secret-out[[:space:]]+string$' "$tmp_dir/help.out" || \
   ! grep -Eq '^  -verifier-key-file[[:space:]]+string$' "$tmp_dir/help.out"; then
  echo "error: credctl issue did not report its registered flags" >&2
  exit 1
fi
if grep -Eq '(^|[[:space:]])--?(secret|password|key)([[:space:]=]|$)' "$tmp_dir/help.out"; then
  echo "error: credctl exposes a secret-bearing argv flag" >&2
  exit 1
fi

echo "PASS: credential issuance security row"
