# CI parity matrix (task 1.1)

This is the source inventory for task 1.1 at template commit
`e558e3684c12c75924453841f7de943cd76ceb45`. Workflow YAML is authoritative;
line references below are intentionally included so a future workflow edit
cannot be mistaken for a parity update.

## Scope and terminology

The original parity task names nine core workflows:

`documentation-check.yml`, `go-advisories.yml`, `guardrails-lint.yml`,
`regression-guard.yml`, `release-coverage.yml`, `release.yml`,
`secret-validation.yml`, `team-validation-fleet.yml`, and
`team-validation.yml`.

`guardrails-build-call.yml` and its reusable implementation
`guardrails-build.yml` are intentionally not counted in those nine. They are
the later isolated MCP image/protocol worker lane, whose deterministic and
model-backed acceptance is tracked by tasks 2.1--2.5. Their source and
non-equivalence to local CI are still called out in the matrix below.

Status meanings:

* **covered** means the local command runs the same checked source gate (or the
  workflow invokes that command directly);
* **partial** means a local command checks the deterministic portion, but the
  workflow adds an event, runner, GitHub API, or publication boundary;
* **CI-only** means no local command is allowed to claim equivalence.

A local or hosted pass does not prove the other environment. The hosted
fallback and configured CI-HOST-A routing are separate observations recorded in
`evidence.md`; this matrix inventories commands and prerequisites, not live
execution results.

## Common environment contract

| Requirement | Source of truth / supported value | Local preparation and limit |
| --- | --- | --- |
| Runner selection | All shell jobs use `runs-on: ${{ fromJSON(vars.CI_RUNNER_LABELS || '["ubuntu-latest"]') }}` (for example `team-validation.yml:30`, `documentation-check.yml:23`). The two `guardrails-build-manual` jobs use `uses:` reusable-workflow callers instead and have no `runs-on` classifier in their caller block. | Local has no GitHub runner assignment. Hosted default is `ubuntu-latest`; configured self-hosted execution is the registered CI-HOST-A pool only. Fork guards are workflow-only. |
| Python | Workflow setup is Python 3.11 for Team Validation, Documentation-adjacent local parity and Go advisories; Python 3.12 for forbidden-file checking; Python 3.10 for Regression Guard. | `python3` plus `pytest`, `pytest-cov`, and `PyYAML`. The local suite uses the interpreter on `PATH`; it does not emulate setup-python minor-version selection. |
| Go | `setup-go` reads `mcp-server/go.mod` in the Go advisory, Team Validation, and fleet jobs. | Go satisfying all module declarations, `CGO_ENABLED=1` for the inventory loop, and module download access (unless already cached). |
| Advisory scanner | `govulncheck` **v1.10.0**, installed with `GOTOOLCHAIN=local go install ...@v1.10.0` (`go-advisories.yml:38`, `scripts/run_local_ci.sh`). | `scripts/run_local_ci.sh` fails closed unless `govulncheck -version` reports exactly v1.10.0. |
| Gitleaks | `.github/scripts/gitleaks-verified.sh` pins Gitleaks **8.24.3**, Linux x86_64 archive SHA-256 `9991e0b2903da4c8f6122b5c3186448b927a5da4deef1fe45271c3793f4ee29c`. | The event wrapper supplies exact boundaries through `GITHUB_EVENT_NAME`/`GITHUB_EVENT_PATH`; a direct local invocation must be `bash .github/scripts/gitleaks-verified.sh <base-sha> <head-sha>`. The script rejects missing boundaries, shallow history, non-Linux/non-x86_64, and missing `git`, `curl`, `sha256sum`, or `tar`. |
| AIGGP gate | Approved AIGGP commit `7d17d6f1baa4357110e57d3a6ffd55fbacdd77f7`, verified by the local action and by `run_local_ci.sh`. | A clean ignored `.devgate` checkout at that SHA and the approved public origin; no automatic clone/install. |
| Docker | Team Validation requires the Docker **CLI** for the context-transport test; no daemon is required by default. | Docker CLI on `PATH`. `MCP_DOCKER_CONTEXT_ENGINE=docker|podman` (or `MCP_DOCKER_CONTEXT_DAEMON=available`) opts into the daemon-backed fixture; it remains skipped by default. This is not a production image build. |
| Git and ranges | Event gates require a clean checkout at the exact head and resolvable base/PR source SHAs. | `scripts/run_local_event_gates.sh` fails closed when a range is absent or cannot be deepened/fetched. |
| Linux-only tools | GitHub shell jobs use Bash, `find`, `grep`, `mapfile`, `jq`, and the pinned Gitleaks binary. | The event secret scan requires Linux x86_64 and network access for the verified Gitleaks download; there is no supported native Windows equivalent for that gate. |

## Nine-workflow deterministic inventory

| Workflow (source anchors) | Deterministic checks and exact hosted/self-hosted job | Local counterpart | Event-only / artifact-only behavior |
| --- | --- | --- | --- |
| `documentation-check.yml:20-140` | `check-doc-length`: `python3 scripts/check_doc_length.py .` and its red-on-drift self-test; `check-broken-links`: `bash scripts/check-doc-links.sh .`; `check-required-sections` and `check-trailing-whitespace` are advisory shell scans; `verify-approved-aiggp` runs the approved checkout action. All jobs use the selected hosted/default or CI-HOST-A runner. | `scripts/run_local_ci.sh` runs the line-cap/self-test and link check and the approved charset/AIGGP gate. It does **not** run the two advisory inline scans or the action wrapper. Run those source blocks manually on Linux when needed. | Push/PR/manual trigger and same-repository fork guard are CI-only. No artifact is produced. |
| `go-advisories.yml:13-82` | `go-advisories`: classifier fixtures (`pytest mcp-server/tests/test_govulncheck_gate.py -q`), pinned install, `govulncheck -json ./...`, and `python3 scripts/govulncheck_gate.py`; `verify-approved-aiggp`. | `scripts/run_local_ci.sh` runs the same fixture, scanner version gate, scan, and classifier, plus the approved checkout checks. | `go-advisory-summary` is a redacted Actions artifact uploaded with `if: always()` (`:54-61`); local scan output is temporary and is not an artifact. |
| `guardrails-lint.yml:33-283` | Event-range changed-file scope; forbidden-file matcher plus self-test; conventional commit scan (advisory); AI attribution scan; always-run compliance summary; approved AIGGP. | `scripts/run_local_event_gates.sh` runs the exact range derivation, forbidden-file matcher/self-test, advisory commit-format check, and AI attribution check. It requires explicit push/PR SHAs. | Event payload, fork guard, `$GITHUB_STEP_SUMMARY`, and the hosted summary job are CI-only. The summary is not an artifact. |
| `regression-guard.yml:21-403` | Static gates: action pins, resource claims, image pins, secret argv, secret inventory, charset, Go/Python discovery, runner isolation, mandatory rows, tool counts, policy-pack lock; then event-bound `scripts/regression_check.py` and a separate inline failure-registry count. PR-only bug-fix analysis, regression-test presence, modified-file registry check, PR comment, and critical-issue failure follow the event condition. | `scripts/run_local_ci.sh` runs the named static gates and self-tests, inventory gates, and approved charset gate. It does **not** invoke `scripts/regression_check.py` or the inline registry-count step. The regression checker can be run directly with explicit valid base/head SHAs; `scripts/run_local_event_gates.sh` covers event-range path checks, not the regression checker or registry step. | Event SHA selection, merge-base logic, PR comments, and modified-file/critical issue handling are GitHub-only. No artifact is uploaded. |
| `release-coverage.yml:15-97` | `coverage` checks the `HEAD^1` generated-report-only exemption, `VERSION`, annotated `v<version>` tag, tag target, and changelog heading; approved AIGGP job also runs. | `python -m pytest tests/test_release_coverage_workflow.py` exercises the deterministic workflow fixture without publishing or certifying a release. It does not replace the live main/tag boundary check; a reviewer may inspect the same shell block in a clean full-history checkout, but that is not a local release pass. | Push-to-main and report-only exemption are event semantics. No artifact. |
| `release.yml:15-155` | `release` verifies semantic annotated tag, tag/HEAD identity, optional `VERSION`, release notes, and creates/reads back the GitHub Release with `GH_TOKEN`; approved AIGGP job gates it. | No local equivalent for GitHub Release creation/read-back. The tag assertions can be inspected manually without claiming publication. | Tag push, write permission, `GH_TOKEN`, GitHub Release API, and publication are CI-only; no artifact. |
| `secret-validation.yml:13-196` | `scan-for-secrets`: verified Gitleaks history scan; `check-env-files`: non-example `.env`, credential filenames and allowlist; `check-hardcoded-secrets`: pattern scan; approved AIGGP. | `scripts/run_local_event_gates.sh` runs the same three deterministic checks after exact push/PR range setup. The direct scanner form is `bash .github/scripts/gitleaks-verified.sh <base-sha> <head-sha>`; the no-argument form is valid only when `GITHUB_EVENT_NAME` and `GITHUB_EVENT_PATH` describe a supported push/PR event. | Push/PR range and fork guard are event-only. No artifact is uploaded; matching values are intentionally reduced to filenames by the local wrapper. |
| `team-validation-fleet.yml:25-213` | `validate-trusted-main`: staged team fixture, team checks, Python discovery/suites, Go discovery/test/build, runner probe and attestation validation/cleanup; approved AIGGP. Manual job calls the isolated build lane. | `scripts/run_local_ci.sh` covers team CLI fixture checks, Python/Go discovery, tests/builds, and deterministic gates. It cannot attest runner identity/isolation or reproduce the `refs/heads/main` condition. | Main-ref guard, bounded concurrency, runner probe/attestation, and manual-dispatch worker call are CI-only. No artifact in this workflow. |
| `team-validation.yml:29-1065` | `validate-teams` fixture checks; `test-python` discovery/suites/coverage; `test-go` discovery/suites/builds; `build-cli` (`cd cmd/team-cli && make build`); 29 named `security-matrix-*` Go test rows; `local-ci-parity` (event gates + canonical local suite); approved AIGGP. | `scripts/run_local_ci.sh` covers team fixture, Python/Go inventories (including `mcp-server` security tests through its declared `go test ./... -race -count=1` and the `cmd/team-cli` `make build` inventory row), advisory and deterministic gates, and Docker CLI transport. The credential-issuance row's additional `credctl` build and fail-closed argv checks are directly runnable with `scripts/run_local_security_credential_issuance.sh`; it preserves the source test selector and uses a disposable binary path. The named-row adapter, `python3 scripts/run_local_security_matrix.py [JOB_ID]`, reads the current workflow and preserves each native shell step. Omitting the ID executes all 29 jobs in workflow order. `scripts/run_local_event_gates.sh` covers the event-range half of `local-ci-parity`. | Main-only team export and `python-coverage-*` / `team-cli` / `local-ci-coverage-*` uploads are CI artifacts. Manual dispatch has no event range and explicitly skips event gates. The separate [security-row qualification](security-row-parity.md) compares individual test outcomes across all three environments. |

### Exact security-row command lookup

The following table records the security jobs at the inventory revision
`e558e3684c12c75924453841f7de943cd76ceb45`. The current
`security-matrix-credential-issuance` job runs
`bash scripts/run_local_security_credential_issuance.sh` from the repository
root. That shared runner uses structured Go output to verify the ten named
tests and checks the CLI's registered flags and missing-key exit directly.
In the historical command inventory, each
entry is pinned to the job start line in `.github/workflows/team-validation.yml`;
the workflow's `Set up Go` step immediately before the command reads the Go
version from `mcp-server/go.mod`. Working directory is the repository root
until the explicit `cd mcp-server`; commands after that change run in the
`mcp-server` directory. A local reproduction must preserve `-count=1 -v` and
the exact `-run` selector; replacing it with an unscoped test command is not
the same check.

| Job (source anchor) | Exact command(s), in workflow order |
| --- | --- |
| `security-matrix-web-failclosed` (`team-validation.yml:241`) | CWD `mcp-server`: `go test ./internal/web -run 'TestRegistryConfiguredInvalidDeniesAllProtectedTraffic\|TestAPIKeyAuth' -count=1 -v` |
| `security-matrix-mcp-fullpath-authz` (`:260`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestStreamableHTTP\|TestLiveRevocationPropagationBound' -count=1 -v` |
| `security-matrix-registry-failclosed` (`:277`) | CWD `mcp-server`: `go test ./internal/auth -run 'TestRegistry\|TestRevocation\|TestPermitsRestrictedOnly\|TestSecretFile' -count=1 -v` |
| `security-matrix-secret-redaction` (`:298`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestSecretLeakRedactionAcrossRealPaths\|TestArgumentPrivacy\|TestGuardrailConfigOmitsSecrets\|TestConfigPublicViewOmitsSecrets\|TestSafeResourceIDRejectsSecrets' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/middleware -run 'TestRedactRequestURI\|TestRequestLoggerWithholdsQueryString' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/notifications -run 'TestRedactURLsInText\|TestWebhookDeliveryFailureLogWithholdsTargetQuery\|TestWebhookTestEventErrorWithholdsTargetQuery' -count=1 -v` |
| `security-matrix-webhook-ssrf` (`:337`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestValidateWebhookURL' -count=1 -v` |
| `security-matrix-clientip-trust` (`:359`) | CWD `mcp-server`: `go test ./internal/clientip ./internal/web ./internal/config -run 'TestDefaultTrustsNoProxy\|TestTrustedPeerHonoursForwarded\|TestBareIPEntryTrusted\|TestMalformedEntryFailsClosed\|TestRateLimitKeyIgnoresForgedForwardedHeaders\|TestTrustedProxyPeerUsesForwardedHeader\|TestForwardedHeaderAnomalyMiddlewarePassesThrough\|TestValidateTrustedProxiesStance' -count=1 -v` |
| `security-matrix-readiness-lifecycle` (`:382`) | CWD `mcp-server`: `go test ./internal/web -run 'TestReadinessReadyWhenAllChecksPass\|TestLivenessIsLocalAndReadinessGatesTraffic\|TestMissingProbeIsNotRunNeverPass\|TestRegistryFailClosedButAbsentIsSkipped\|TestPolicyHonesty\|TestLifecycleDrainingAndStoppedAreNonReady\|TestReadinessEvidenceIsBounded\|TestHealthReadyHandlerStatusCodes' -count=1 -v` |
| `security-matrix-cors-preflight` (`:405`) | CWD `mcp-server`: `go test ./internal/config ./internal/web -run 'TestEffectiveCORSOrigins\|TestEffectiveCORSOriginsDoesNotAliasCaller\|TestPreflightDeclaredRouteOnly\|TestPreflightGuardLeavesNonOptionsUntouched' -count=1 -v` |
| `security-matrix-exposure-registry` (`:426`) | CWD `mcp-server`: `go test ./internal/web -run 'TestExposureRegistry' -count=1 -v` |
| `security-matrix-static-asset-bypass` (`:449`) | CWD `mcp-server`: `go test ./internal/web -run 'TestR1909' -count=1 -v` |
| `security-matrix-spa-confinement` (`:470`) | CWD `mcp-server`: `go test ./internal/web -run 'TestSPAHandler' -count=1 -v` |
| `security-matrix-resource-permission` (`:491`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestResourcePolicyMatrixCoversEveryRegisteredResource\|TestStreamableHTTPResourceReadAuthorization\|TestAuthorizeResourceReadDeniesWithoutPrincipal' -count=1 -v` |
| `security-matrix-audit-durability` (`:516`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestMCPAuditDurabilityFailsClosed\|TestMCPAuditDurabilityRecorded' -count=1 -v` |
| `security-matrix-rotation-audit` (`:542`) | CWD `mcp-server`: `go test ./internal/auth -run 'TestRotationAudit' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/audit -run 'TestLogRotation' -count=1 -v` |
| `security-matrix-webhook-rotation` (`:565`) | CWD `mcp-server`: `go test ./internal/notifications -run 'TestWebhookSigningKey\|TestWebhookRotation\|TestWebhookKeyFingerprint\|TestWebhookSigningHeaders' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/audit -run 'TestLogWebhookRotation' -count=1 -v` |
| `security-matrix-legacy-acceptance` (`:588`) | CWD `mcp-server`: `go test ./internal/config -run 'TestLegacyAcceptance\|TestValidateRejectsMalformedLegacyDeadline' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/web -run 'TestAPIKeyAuth_LegacyAcceptanceRemovalSwitch' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/mcp -run 'TestRequireBearerWithPolicyLegacyRemovalSwitch' -count=1 -v` |
| `security-matrix-security-headers` (`:611`) | CWD `mcp-server`: `go test ./internal/web -run 'TestSecurityHeaders' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/config -run 'TestEmitsHSTS\|TestHSTSHeaderValueIsBounded' -count=1 -v` |
| `security-matrix-storage-transit` (`:632`) | CWD `mcp-server`: `go test ./internal/config -run 'TestValidateStorageTransit\|TestValidateCouplesStorageTransitToProfile' -count=1 -v` |
| `security-matrix-default-credentials` (`:651`) | CWD `mcp-server`: `go test ./internal/config -run 'TestIsPlaceholderCredential\|TestValidateNoProductionDefaultCredentials\|TestValidateCouplesDefaultCredentialGateToProfile' -count=1 -v` |
| `security-matrix-secret-sources` (`:672`) | CWD `mcp-server`: `go test ./internal/secretfile ./internal/config -run 'TestPermitsRestrictedOnly\|TestReadAcceptsRestrictedFile\|TestReadRejectsNonRegularAndPermissive\|TestResolveSecretSourcesFromFiles\|TestResolveSecretSourcesInlineWins\|TestResolveSecretSourcesFailsClosed\|TestValidateRequiresASecretSource\|TestSecretFileSourceFeedsTheExistingGates\|TestProviderKeysAcceptFileSources' -count=1 -v` |
| `security-matrix-webhook-atrest` (`:694`) | CWD `mcp-server`: `go test ./internal/secretbox -count=1 -v`; then CWD `mcp-server`: `go test ./internal/database -run 'TestWebhookScan\|TestWebhookSeal\|TestWebhookRotationEventFingerprint' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/config -run 'TestValidateWebhookEncryption\|TestValidateCouplesWebhookEncryptionToStartup' -count=1 -v` |
| `security-matrix-debug-binding` (`:716`) | CWD `mcp-server`: `go test ./internal/config -run 'TestPProfDeadline\|TestValidateDebugEndpoint\|TestDebugEndpointActive\|TestValidateCouplesDebugPostureToStartup' -count=1 -v` |
| `security-matrix-verifier-key-strength` (`:737`) | CWD `mcp-server`: `go test ./internal/keymaterial ./internal/auth ./internal/config -run 'TestVerifierKeyEntropyBits\|TestValidateVerifierKeyEntropyRejectsWeak\|TestNewRejectsZeroEntropyVerifierKey\|TestValidateCredentialVerifierKeyStrength\|TestValidateCouplesVerifierKeyStrengthToStartup' -count=1 -v` |
| `security-matrix-ingress-posture` (`:760`) | CWD `mcp-server`: `go test ./internal/config -run 'TestValidateIngressPosture\|TestValidateIngressPostureRejectsWeakRecordFile\|TestValidateCouplesIngressPostureToStartup\|TestIngressPreflightPath' -count=1 -v` |
| `security-matrix-credential-validity` (`:783`) | CWD `mcp-server`: `go test ./internal/auth -run 'TestRegistryRequiresExpiry\|TestRegistryRejectsOverLongValidity\|TestRegistryValidityWindowMeasuredFromIssuedAt\|TestRegistryValidityBoundAppliesToReloadAndRotate\|TestMaxCredentialValidityPublished' -count=1 -v` |
| `security-matrix-credential-issuance` (`:811`) | CWD `mcp-server`: `go test ./internal/auth -run 'TestIssuedCredentialResolvesThroughTheRealRegistry\|TestIssuedRecordCarriesNoSecret\|TestIssueRefusesUnknownRoleAndEmptyScopes\|TestIssueRefusesInvalidValidity\|TestGenerateCredentialSecretIsRandomAndSized\|TestRegistryFileRoundTripIsServerLoadable\|TestWriteRegistryFileRefusesInvalidSet\|TestWriteRegistryFileRefusesSymlink\|TestRevokeInFileDeniesOnReload\|TestLoadRegistryFileRefusesLooseMode' -count=1 -v`; then CWD `mcp-server`: `go build ./cmd/credctl`; then CWD `mcp-server`: `if ./credctl list --registry /nonexistent.json; then exit 1; fi` and `if ./credctl issue --help 2>&1 | grep -qE '\-\-(secret|password|key)[ =]'; then exit 1; fi` |
| `security-matrix-mutation-kill` (`:865`) | CWD `mcp-server`: `go test ./internal/mutationkill -count=1 -v` |
| `security-matrix-tool-schema-handler` (`:894`) | CWD `mcp-server`: `go test ./internal/mcp -run 'TestToolSchemaHandlerConformance' -count=1 -v` |
| `security-matrix-controlplane-evidence-retention` (`:917`) | CWD `mcp-server`: `go test ./internal/controlplane -run 'TestEvidenceStore\|TestNewEvidenceStore\|TestStoredRecord\|TestPromoteRetainsItsAcceptanceEvidence\|TestPromoteStatesWhenEvidenceIsNotRetained' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/config -run 'TestValidateAcceptsAnUnconfiguredEvidenceStore\|TestValidateRefusesRetentionWithNoStore\|TestValidateRefusesAStoreWithNoRetentionWindow\|TestValidateEvidenceRetentionBounds\|TestValidateEvidenceRetentionCouplesSigningToProfile\|TestValidateCouplesEvidenceRetentionToStartup' -count=1 -v`; then CWD `mcp-server`: `go test ./internal/mcp -run 'TestControlPlaneResourceReportsEvidenceRetention\|TestControlPlaneResourceOmitsRetentionWhenUnconfigured' -count=1 -v` |

The `:line` suffixes above are stable line anchors in this source snapshot;
the job IDs are the YAML keys, not display-name guesses. The exact multiline
source remains authoritative if a later edit moves a line.

## Complete nine-workflow job inventory

There are 62 YAML jobs across the nine workflows. This prevents a workflow
table row from hiding a job that has different event or runner semantics.
Job IDs are listed exactly as parsed from each workflow; `reusable` means the
job has `uses:` and therefore does not have a local `runs-on` shell command.

| Workflow | Job IDs (source file is authoritative) |
| --- | --- |
| `documentation-check.yml` | `check-doc-length` (`:20`), `check-broken-links` (`:43`), `check-required-sections` (`:58`), `check-trailing-whitespace` (`:99`), `verify-approved-aiggp` (`:121`) |
| `go-advisories.yml` | `go-advisories` (`:13`), `verify-approved-aiggp` (`:63`) |
| `guardrails-lint.yml` | `check-scope-boundaries` (`:33`), `check-forbidden-files` (`:80`), `validate-commit-messages` (`:116`), `check-ai-attribution` (`:177`), `guardrails-summary` (`:244`), `verify-approved-aiggp` (`:264`) |
| `regression-guard.yml` | `regression-check` (`:21`), `verify-approved-aiggp` (`:384`) |
| `release-coverage.yml` | `coverage` (`:15`), `verify-approved-aiggp` (`:78`) |
| `release.yml` | `release` (`:15`), `verify-approved-aiggp` (`:136`) |
| `secret-validation.yml` | `scan-for-secrets` (`:13`), `check-env-files` (`:28`), `check-hardcoded-secrets` (`:113`), `verify-approved-aiggp` (`:177`) |
| `team-validation-fleet.yml` | `guardrails-build-trusted-main-manual` (`:16`, **reusable**), `validate-trusted-main` (`:25`), `verify-approved-aiggp` (`:194`) |
| `team-validation.yml` | `guardrails-build-manual` (`:20`, **reusable**), `validate-teams` (`:29`), `test-python` (`:68`), `test-go` (`:150`), `build-cli` (`:208`), all 29 `security-matrix-*` jobs listed above (`:241`--`:917`), `local-ci-parity` (`:938`), `verify-approved-aiggp` (`:1046`) |

The two reusable jobs are intentionally distinguished from shell jobs:
`team-validation-fleet.yml:16` and `team-validation.yml:20` call the pinned
`guardrails-build.yml` workflow and do not themselves provide a local command.
The worker's image/protocol command mapping belongs to tasks 2.1--2.5.

## Worker workflows outside the nine-count

`guardrails-build-call.yml:16-20` is a guarded caller that invokes
`guardrails-build.yml` at a pinned reusable-workflow commit. The reusable
workflow's deterministic guest checks are the production image build and MCP
protocol initialize/list/call receipt, with signed source-SHA and digest-bound
output. They require an operator-configured worker service, OIDC and runner
service registry, an isolated guest, and the worker's pinned AIGGP helper. No
local command or ordinary hosted job can claim that trust boundary. The local
`scripts/run_mcp_image_codex_harness.sh` is an on-demand rootless Podman
counterpart only; the model-backed Codex smoke is manual and never part of an
unattended build. See tasks 2.1--2.5 and `docs/ci/guardrails-per-build-worker.md`.

## Explicit gaps handed to task 1.4

1. The [named security checks](security-row-parity.md) have a dedicated comparison.
   Retain row-level receipts when their workflow commands, test selectors or helper scripts change.
2. Keep documentation required-sections and trailing-whitespace scans marked
   advisory; the canonical local entry point currently omits these inline
   scans. On SHA `238107210fa7ddfc9770a27fa3e843674284e12d`, CI-HOST-A reported 641
   required-section diagnostics across 339 files and 24 whitespace-affected
   files. See [task 1.4b evidence](task-1.4b-parity-evidence.md); do not count
   these advisory findings as blocking failures.
3. Keep release coverage and release publication CI-only. No local command may
   claim tag certification or GitHub Release publication.
4. Keep runner identity, fork eligibility, attestations, Actions artifacts,
   summaries/comments, and per-build worker receipts CI-only. A hosted or CI-HOST-A
   result must not be inferred from a local pass. Include direct regression-check
   and registry-step outputs in parity evidence when those workflow steps are
   reviewed; the canonical wrapper omits them.
