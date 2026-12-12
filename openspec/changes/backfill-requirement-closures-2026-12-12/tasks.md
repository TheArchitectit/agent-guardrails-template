# Tasks — backfill-requirement-closures-2026-12-12

Each batch is two commits: the markers land first (the commit the rows cite), the
closure cells + ledger rows + sealed bundles second. A batch is pushed only when
`spec_state_gate.py --repo .` reconciles its range.

## 1. The semantic-filtering / injection / evidence controls (25 requirements) — 24 bound, 1 WIRED

- [x] 1.1 `categories-and-actions` — bind 02 (classifier identity) and 03
  (fail-closed boundary); `01` stays WIRED (corpus + failure-mode validation is
  not implemented — the gap is named).
- [x] 1.2 `classification-and-mediation` — bind 01/02/03 to the pipeline,
  fail-closed and redaction-disclosure controls.
- [x] 1.3 `evidence-and-conformance` — bind all six to the envelope +
  conformance-corpus + redaction + drift controls.
- [x] 1.4 `prompt-injection-classification-and-mediation` — re-key the three
  title cells to ids and bind.
- [x] 1.5 `prompt-injection-evidence-and-conformance` — bind 01-04 (envelope,
  corpus, false-positive budget, retained report store).
- [x] 1.6 `semantic-filtering-categories-and-actions` — bind 01-03.
- [x] 1.7 `semantic-filtering-evidence-and-conformance` — bind 01-03.

## 2. Provenance and policy (10 requirements) — 9 bound, 1 WIRED

- [x] 2.1 `indirect-injection-provenance-records` 01-03.
- [x] 2.2 `policy-and-conformance` 01-02.
- [x] 2.3 `provenance-policy-and-conformance` 01-02.
- [x] 2.4 `provenance-records` 01-03.

## 3. Sandbox / isolation (11 requirements) — 10 bound, 1 WIRED

- [x] 3.1 `conformance-and-evidence` 01-02.
- [x] 3.2 `isolation-levels` 01-03.
- [x] 3.3 `sandbox-conformance-and-evidence` 01-03.
- [x] 3.4 `sandbox-isolation-levels` 01-03.

## 4. Server, web, auth, control plane (6 requirements) — all bound

- [x] 4.1 `assembly-runtime-evidence` 01-02.
- [x] 4.2 `ide-selection-contract`, `optional-mcp-surface-authorization`,
  `postgres-connection-credential-encoding`, `mcp-docker-context`.

## 5. CI, workflow and script surfaces (33 requirements) — 26 bound, 1 WIRED, 6 unbound

- [x] 5.1 Constructor / scanner / attribution: `agent-install-path-preservation`,
  `gitleaks-runner-installation`, `commit-attribution-records`.
- [x] 5.2 CI parity / toolchain / advisory: `ci-environment-parity`,
  `legacy-ci-go-toolchain-selection`, `go-advisory-automation`,
  `gitlab-python-job-dependencies`, `local-draft-ci-evidence`.
- [x] 5.3 Guards and release: `regression-guard-committed-diff`,
  `regression-guard-step-output`, `release-metadata-delivery`,
  `test-fixture-permissions`, `validation-regex-cache`,
  `python-test-suite-inventory`, `python-utc-timestamps`.
- [x] 5.4 Team CLI: `team-cli-backend-distribution`, `team-cli-output-contract`.
- [ ] 5.5 Pin ownership: `devgate-pin-ownership` (record-deliverable),
  `audit-proposal-text-integrity` (doc/citation control).

## 6. IDE, Pi, platform skills, Docker pilot, K8s (26 requirements) — 12 bound, 11 WIRED, 3 unbound

- [x] 6.1 `ide-client-initialization`, `ide-rest-endpoint`,
  `jetbrains-plugin-compatibility`, `ide03-jetbrains-runtime`.
- [x] 6.2 `pi-mcp-sdk-development`, `pi-package-identity`,
  `platform-skill-file-destinations`.
- [x] 6.3 `kubernetes-profile-evidence`, `mcp-session-topology`,
  `mcp-image-codex-client-acceptance`.
- [x] 6.4 `local-docker-compose-pilot`: 01/04/05/06 bound to the Compose/launcher
  contract control; the six PowerShell-runtime clauses WIRED with the host
  blocker; `tpl-43` WIRED/NOT_RUN (no authorized Windows host).

## 7. Docs and records (16 requirements) — 9 bound, 7 unbound with blockers

- [x] 7.1 `openspec-archive-provenance`, `openspec-catalog-identity`,
  `openspec-strict-validation` — DOC-DELIVERABLE, bound to the process docs and
  the catalog controls.
- [x] 7.2 `javascript-dependency-advisory-review`, `go-advisory-evidence`,
  `numbered-design-status-evidence`, `external-consumer-verification`,
  `multi-instance-revocation-evidence`, `operational-recovery-rehearsal`,
  `organization-scoped-document-access`, `platform-state-evidence`,
  `rollout-inventory-and-ownership`, `production-deployment-procedure` —
  RECORD/DOC deliverables where the record is the product; content-contract
  control where one exists, otherwise WIRED/NOT_RUN with the blocker named.

## 8. Repair and ceremony

- [x] 8.1 Re-pin `control-plane.manifest.json` — the id-assignment marker commit
  changed three component source digests and left
  `TestCheckedInManifestMatchesTheTree` red; record it in the failure registry.
- [ ] 8.2 `regenerate_openspec.py --root .` (gap re-pin, acceptance re-seal,
  proof ledger, index, checksums).
- [ ] 8.3 `openspec archive backfill-requirement-closures-2026-12-12`,
  `validate --all --strict`, `spec_state_gate.py --repo .` OK.
