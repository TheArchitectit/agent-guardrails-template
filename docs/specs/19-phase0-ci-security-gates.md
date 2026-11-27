# OpenSpec 19: Phase 0 Same-Commit CI Security Gates

**Status:** PARTIAL. Several controls are implemented and enforced in CI;
this document does not claim the full Phase 0 matrix is enforced. Enforced today
(each with a fail-closed gate and a red-on-drift fixture): R19-10 package and
test discovery, R19-11 the 500-line/link/line-count gate, R19-12 nonzero test
floors, R19-13 runner trust and repository isolation (static gate + host probe),
R19-14 path-filter safeguards and mandatory-row reachability, R19-15 action
full-SHA and image digest pinning. **Still proposed:** R19-13's external
required-check configuration and the full negative-control matrix as
branch-protection settings, and R19-16 release blocking. Dated implementation
records live in [`19-implementation-notes.md`](19-implementation-notes.md) so
this file stays within the 500-line limit (R19-11).
**Owner:** Project maintainer (solo-maintainer defaults below).
**Scope:** Same-commit blocking validation for web, MCP, configuration, deployment,
secret, documentation, build, and regression controls.
**Related:** [11 — authorization](11-authorization-scopes-and-roles.md),
[12 — web exposure](12-web-exposure-boundary.md), [13 — webhook SSRF](13-webhook-ssrf-hardening.md),
[16 — auth remediation](16-authentication-authorization-and-evidence-remediation.md).

## 1. Problem and source-grounded baseline

Phase 0 needs one decision surface: a commit is releasable only when every required
security and correctness control has produced an attributable result for that exact
commit. The current repository does not yet provide that contract:

- `.github/workflows/regression-guard.yml:25-31` runs both regression invocations
  with `|| true`; `:214-222` warns rather than failing when a bug-fix commit has no
  regression test.
- `.github/workflows/secret-validation.yml:18-27` scans full checkout history with
  Gitleaks and `:37-49` fails on non-example `.env` files, but
  `:54-83` makes credential-file findings warning-only and `:93-126` makes
  hardcoded-secret findings warning-only. Its triggers cover pushes/PRs for
  `main`/`develop`, not release tags or a release candidate event. Existing
  workflow actions use mutable version tags (for example `actions/checkout@v4`),
  not the immutable full-SHA pins required by Spec 17 R17-11.
- `.github/workflows/documentation-check.yml:3-8` is PR-only and path-filtered;
  its line-count and link jobs are therefore not an unconditional same-commit
  release gate. Required documentation results must also cover push/release refs.
- `.github/workflows/team-validation-fleet.yml:15-20` is a trusted `main`-only
  self-hosted CI-HOST-A job. `.github/workflows/team-validation.yml:3-15` also runs
  on the CI-HOST-A fleet; every job carries the fork guard, so a fork PR's jobs are
  skipped by GitHub before a runner is assigned and untrusted code never
  executes on the private host.
- Go is split across `mcp-server/go.mod`, `cmd/team-cli/go.mod`, and
  `examples/go/go.mod`; no `go.work` was found. Current team validation tests
  `mcp-server`, builds `cmd/team-cli`, and omits `examples/go`; neither build
  is evidence that each module's tests ran. A gate that tests only one module
  is incomplete.
- Existing Windows-only failures are known evidence limits, not passes: the focused
  MCP suite previously hit Python `fcntl` and Windows symlink privilege failures
  ([16](16-authentication-authorization-and-evidence-remediation.md) Sec. 3).

This proposal closes those gaps without changing any workflow in this document.
Required status checks MUST be configured outside repository-controlled workflow
files (for example, protected-branch/ruleset required checks or an external gate
service) so a pull request cannot make its own gate optional by editing YAML.

## 2. Gate model and result semantics

### 2.1 Same-commit rule

For commit `C`, every required check MUST check out `C` (or a trusted immutable
merge ref whose tree is exactly `C`), record the commit SHA, tool versions, runner
class, command, and artifact locations, and report one terminal result. A result
from another SHA, a stale rerun, a local-only command, or a job cancelled before
its assertions execute is not evidence for `C`.

The external required-check policy MUST require all matrix rows below for the
applicable event. A green aggregate is invalid if a required row is absent,
renamed, skipped without an allowed reason, or reports `NOT_RUN`.

### 2.2 Result vocabulary

Every row and individual assertion uses exactly one of:

- **PASS:** all required assertions executed and passed.
- **FAIL:** an assertion executed and failed, a forbidden effect occurred, or a
  command returned nonzero.
- **SKIP:** the control is intentionally inapplicable under a declared, reviewed
  condition (for example no webhook feature is present); the job MUST emit the
  condition and justification. Security controls default to not skippable.
- **NOT_RUN:** setup, checkout, dependency installation, runner allocation, path
  filtering, timeout, cancellation, missing fixture, or other interruption
  prevented execution. `NOT_RUN` is non-releaseable and MUST NOT be converted to
  `SKIP` by a wrapper.

No command in a required gate may use `|| true`, `continue-on-error`, warning-only
success, broad exception swallowing, or an unconditional `exit 0`. Expected
negative tests must invert assertions explicitly: the protected operation is
expected to deny, while any unauthorized effect is a failure.

## 3. Proposed Phase 0 blocking matrix

The following check names are stable identifiers for external branch-protection
configuration. Exact implementation may use one or more jobs, but the identifiers,
coverage, status semantics, and same-commit evidence are normative.

| Check ID | Required coverage | Minimum blocking assertion |
|---|---|---|
| `R19-web-negative` | Web route, method, exposure, CORS, proxy, static-asset controls | Every unlisted route/method, suffix trick, path normalization variant, forged forwarded IP, and unauthorized mutation is denied; preflight never authorizes an effect. |
| `R19-mcp-negative` | MCP bearer, tool/resource dispatch, authorization and argument privacy | Missing, malformed, insufficient-scope, insufficient-role, wrong-project, legacy, and unauthorized resource/tool calls deny before effects; config secrets and fake argument secrets are absent from output/log evidence. |
| `R19-registry-fail-closed` | Configured registry load and verifier/catalog validation | Malformed, unreadable, empty, duplicate, unknown-scope/role, or invalid verifier registry makes readiness fail or protected web and MCP traffic deny; no legacy fallback widens access. |
| `R19-secret-boundary` | Full-history secret scan plus env/config resource scans | Gitleaks, `.env`/credential-file detection, and hardcoded-secret checks fail on a real finding; synthetic fixtures prove allowlisted examples are bounded and cannot hide a real finding. |
| `R19-webhook-ssrf` | Webhook create/update and both delivery paths | Private/special/mixed DNS answers, rebinding, prohibited literals, redirects, unsafe ports/schemes, and resolver uncertainty never reach a socket; event and test delivery enforce the same policy. |
| `R19-deploy-readiness` | Deployment profiles, listener exposure, readiness and migration | Invalid production CORS/proxy/bind settings fail closed; readiness reflects dependency/registry/migration state; migrations are deterministic, bounded, and rollback-safe. |
| `R19-assets-cors-proxy` | Static route allowlist, CORS origins, trusted proxy | Only declared assets are public; `/api/*.js`-style suffixes and unsafe methods require auth; wildcard production CORS and forged client IPs are rejected. |
| `R19-package-build-test` | Python tests and every Go module | Python tests, `go test` (including race where supported), and builds run for `mcp-server`, `cmd/team-cli`, and `examples/go`; no module may be silently omitted. |
| `R19-provenance` | Actions and image identity | Every action is pinned to a reviewed full commit SHA, production image to a digest, and the executed identity is recorded; mutable tag-only references fail. |
| `R19-secret-scan` | Dedicated immutable full-history scan | The scan covers the complete commit history for `C`, publishes detector/location/severity evidence, and fails unresolved real findings. This is separate from source regex checks. |
| `R19-docs` | Markdown links and line limit | Internal links resolve, changed and release-tree Markdown is checked on push and PR, and every Markdown file is at most 500 lines. Broken links or over-limit docs fail. |
| `R19-test-floor` | Nonzero executed-test floor and regression signal | A configured positive test count is required per applicable package/module; zero tests, missing discovery, swallowed failures, and regression-check nonzero exit are failures. |

`R19-secret-boundary` and `R19-secret-scan` may share downloaded artifacts but MUST
remain separately visible results: a regex/config finding cannot substitute for
full-history Gitleaks, and a Gitleaks pass cannot substitute for environment and
resource-boundary tests.

## 4. Normative R19 requirements

### R19-01 — Required same-commit matrix

The external required-check policy MUST require every applicable matrix row in Sec. 3
on PRs (same-repository PRs on the CI-HOST-A fleet behind the fork guard; fork PRs
are skipped before runner assignment), pushes to protected `main`, and
release-candidate tags or manual release dispatches bound to an immutable SHA.
The solo maintainer configures and records the required-check list in GitHub
branch/ruleset settings **outside** the editable workflow YAML; if those
settings cannot be verified, the release gate is NOT_RUN. A check name MUST be
stable and owned outside the repository's editable workflow definitions. Any
missing, renamed, stale-SHA, `NOT_RUN`, or unexplained `SKIP` result blocks merge
and release.

### R19-02 — No swallowed errors

Required commands MUST preserve nonzero exit status and fail the row. Reports may
collect diagnostics, but collection MUST not mask the original failure. A warning
is informational only when the underlying assertion passed; it cannot represent a
security failure, missing test, or unresolved scan.

### R19-03 — Web and MCP negative controls

The matrix MUST execute real web middleware/handler and StreamableHTTP MCP calls,
not only helper-unit tests. It MUST include positive authorized controls and
negative controls for missing credentials, wrong credentials, scope/role/resource
mismatch, legacy fallback, path/method bypasses, public-route drift, and
`guardrail://config` or equivalent sensitive resources. Each denied case MUST
assert both the stable denial and zero protected side effect.

### R19-04 — Prove negative controls kill the gate

For each security row, the acceptance harness MUST have a mutation test or
controlled fixture that intentionally removes/bypasses the protection. The
harness MUST observe the check change from PASS to FAIL and restore the protected
version before publishing PASS. At minimum, kill tests cover: an auth bypass,
an MCP authorization bypass, a configured-registry fallback, an SSRF private
address/redirect bypass, a wildcard production CORS acceptance, a secret fixture,
and a broken documentation link. A test suite that passes only because its
negative assertion is never exercised is not acceptance evidence.

### R19-05 — Configured registry fails closed

When registry configuration is present, malformed JSON, unreadable files, empty
records, duplicate IDs/verifiers, unknown catalog values, invalid expiry/revocation
state, or unusable verifier material MUST produce `NOT_READY`/startup failure or
protected-request denial on both transports. The implementation MUST NOT set a
nil registry and restore unrestricted legacy behavior. An absent registry may be
allowed only under an explicitly bounded migration mode that cannot authorize
privileged or mutating operations.

### R19-06 — Secret leakage and resource boundaries

Full-history Gitleaks, environment-file/config filename checks, hardcoded-secret
checks, and sensitive-resource tests MUST fail on real findings. Test fixtures
MUST use unmistakably synthetic values and narrow documented exclusions only.
Logs, metrics, MCP responses, errors, and evidence MUST omit DB passwords, API
keys, verifier/JWT secrets, raw credentials, webhook secrets, and nested fake
secrets. A scanner failure or unresolved finding blocks release regardless of
whether another scanner is green.

### R19-07 — Webhook SSRF control

Acceptance tests MUST use deterministic resolver and dialer fixtures with no
external network. They MUST prove no connection for private, loopback, link-local,
metadata, special-purpose, mixed, rebinding, malformed, or policy-uncertain
answers; no redirects by default; bounded retries; and equivalent enforcement
for normal delivery and test events. A policy-denied destination is a failed
outcome, never success or a retryable transport failure.

### R19-08 — Deployment, readiness, and migration

Production profiles MUST reject wildcard/empty CORS, undeclared trusted proxies,
and unsafe bind/exposure combinations instead of silently rewriting them.
Readiness MUST be false or protected traffic denied when required registry,
migration, or dependency state is invalid. Migration tests MUST cover clean apply,
repeat/idempotent apply, partial-failure rollback, and refusal to proceed with an
incompatible schema. No test may use production credentials or a production DB.

### R19-09 — Static assets, CORS, and proxy trust

Static access MUST come from explicit route/method declarations, never filename
suffixes or arbitrary `OPTIONS`. Tests MUST cover `/api/ingest/evil.js`, method
variants, encoded/path-normalized forms, and undeclared routes. Production CORS
must enumerate origins; untrusted forwarded headers must not change audit,
rate-limit, or authorization identity. These controls align with Spec 12 and
remain blocking even when the UI is otherwise healthy.

**Status (2026-10-15).** The proxy-trust half is WIRED + EXERCISED: the
client-IP trust boundary (Spec 12 Sec. 3.4, `internal/clientip`) derives the
effective client IP from an explicit `TRUSTED_PROXIES` stance and installs it as
`echo.IPExtractor`, so an untrusted forwarded header cannot change the
rate-limit key or log attribution. Row `security-matrix-clientip-trust`; mutation
kill `clientip-stance-trusts-every-peer`. The static-suffix half is already
covered (`TestAPIKeyAuth_StaticExtensionDoesNotBypassAuth`, `/api/ingest/x.js`
POST → 401). The production-CORS-enumeration and shared static-route-registry
halves remain **NOT_RUN** (Spec 12 Sec. 3.1/Sec. 3.3).

### R19-10 — Complete package and test coverage

The package gate MUST enumerate modules from the repository and execute each Go
module, rather than assuming a `go.work` workspace. It MUST run Python tests and
all applicable Go tests/builds, record discovered and executed test counts, and
fail on compilation, race, test, or package-discovery errors. Known Windows-only
failures (`fcntl`, symlink privilege) are `FAIL` or `NOT_RUN` with a required
supported-runner rerun, never PASS and never an undocumented SKIP.

**Status (2026-10-17).** Enumeration is now WIRED + EXERCISED, for **both**
Go modules and Python suites. The gap was narrow but real: there is no `go.work`
in this repository (so a workspace assumption was never available), and the
module list was hardcoded in three places — the `team-validation.yml` test/build
steps, the `team-validation-fleet.yml` steps, and `.guardrails/test-floor.json`
— all naming the same three modules. The Python half had the same defect class:
CI ran one hardcoded `pytest scripts/` invocation, so the `examples/python`
loader suite (32 tests) escaped every Python run entirely.

**Go half.** New fail-closed `scripts/check_go_modules.py` discovers every
`go.mod` in the tree (excluding `.git`, `node_modules`, `vendor`, `testdata`)
and requires an inventory row per discovered module **and** an existing module
per row; a discovered module with no row, a stale row, a duplicate row, a
missing command/floor/applicability field, a non-positive `min_tests`, or an
empty scan scope each FAIL. The CI steps no longer name modules: they iterate
`.guardrails/test-floor.json` and run each row's declared `test_command` and
`build_command`, then check the declared positive floor. Red-on-drift is proven
both ways — `scripts/test_check_go_modules.py` (10 cases) and a live fourth
`go.mod` flipping the gate FAIL.

**Python half.** New fail-closed `scripts/check_python_tests.py` discovers every
directory holding a pytest-collectable file (`test_*.py` / `*_test.py`, pytest's
default `python_files`, matched case-sensitively so the illustrative
`EXAMPLE_REGRESSION_TEST.py` template is not mistaken for a live suite) and
requires an inventory row per discovered suite **and** an existing suite per row
in the new `.guardrails/python-test-floor.json` (a non-empty `test_command`, a
positive `min_tests` and a non-empty `applicability` per row). CI no longer
hardcodes a pytest path: `team-validation.yml` and the trusted-main fleet lane
run the discovery gate then iterate the inventory executing each row's declared
`test_command` before enforcing its floor. Red-on-drift is proven by
`scripts/test_check_python_tests.py` (12 cases: undocumented suite, stale row,
duplicate row, missing field, non-positive floor, empty scope, missing inventory,
plus positive controls for `_test.py` discovery and cache/vendor exclusion).

Rows: `regression-guard.yml` step `Go module discovery (Spec 19 R19-10)` and
`Python test discovery (Spec 19 R19-10)`; `team-validation.yml` + the
trusted-main fleet lane steps `Enforce Go module discovery (Spec 19 R19-10)` /
`Enforce Python test discovery (Spec 19 R19-10)` followed by `Test and build
every enumerated Go module` and `Run every enumerated Python test suite`.
R19-12's inventory fields are now declared and enforced per module and per
suite. Named limit: enumeration covers collectable test files by directory; a
Python suite whose tests are not named `test_*.py`/`*_test.py` is outside the
default `python_files` and would need an explicit override, and the Windows-only
`fcntl`/symlink rerun (R19-10) is still not a separate row.

### R19-11 — Documentation and 500-line invariant

The documentation gate MUST run on PR and protected push/release events. It MUST
check internal Markdown links, including links in the new spec, and enforce a
hard maximum of 500 lines per Markdown file. Path filtering may optimize work but
must not omit release-wide checks or permit a changed documentation dependency to
escape validation. This spec itself MUST remain at or below 500 lines.

**Status (2026-10-18). WIRED + EXERCISED — the gate had never run on push, and
would have failed if it had.** Three independent defects, all fixed the cause:

1. **It never ran on a protected push.** `documentation-check.yml` triggered on
   `pull_request` only, path-filtered to `docs/**` and `*.md`. Every push to
   `main` skipped the link check and the cap entirely; the last time the
   workflow executed at all was a PR in 2026-08-23. The trigger is now
   `push: [main, master]` **unfiltered** (plus PR and `workflow_dispatch`), so a
   changed documentation dependency cannot escape validation (R19-14's rule).
2. **The link checker was wrong in both directions.** It reported **51**
   findings of which **31 were false positives**, and it exited `0` from a shell
   pipeline that ended in `grep -c` — so the script that CI treats as the
   blocking control did not fail on a broken link at all when invoked that way.
   Three false-positive classes: a construct-level regex matched `[text](t.md)`
   greedily across a line, so nested brackets in link *text* made the *text* the
   reported target (`(see [secrets-management.md](secrets-management.md))`);
   fenced code blocks and inline code spans were scanned, so a documented
   example pattern `[.*](.*\.md)` was reported as a missing file; and a
   fragment/query was not stripped before the existence test. Rewritten
   fence-aware and inline-code-aware, extracting targets from the `](…)`
   suffix, stripping `#`/`?`, and **fail-closed on an empty scan** (no Markdown
   file, or zero resolved internal links, is a FAILURE — “I matched nothing” is
   not “everything is correct”). It now resolves **961 internal links across
   457 files**, and the 20 genuinely broken links are fixed: archived sprint
   cross-references repointed to the live `docs/workflows/` and
   `docs/getting-started/` paths, release-note `../CHANGELOG.md` and
   `../mcp-server/API.md` corrected to `../../../` (the files sit three levels
   deep in `docs/releases/archive/`), and two gap-analysis references pointed at
   the `docs/teams/` documents that now carry that material.
3. **The 500-line cap was a sentence, not a control.** It lived in
   `docs/standards/modular-documentation.md` and as an inline shell loop in the
   PR-only job; **15 tracked files were over it**. New
   `scripts/check_doc_length.py` is the enforcement: it counts tracked Markdown,
   fails every file over 500 lines unless declared, requires a **scope class**
   (`immutable-record` | `dated-snapshot`) **and a written reason** on every
   exemption, and fails a **stale** exemption (a file that is gone, or is now
   within the cap) so the list cannot rot into a blanket. A missing manifest is
   strict (everything enforced), never a silent skip. The five *live* docs over
   the cap were split at section boundaries — `deployment-guide.md` (1049) into
   guide + configuration + troubleshooting + operations; `03-features.md` (641)
   into part 1 + trust/ecosystem part 2; `halt-conditions-design.md` (614) into
   design + implementation notes; `ide/testing-guide.md` (504) and
   `security-audit-config.md` (502) each into document + appendix. The remaining
   **10** over-cap files are immutable records (the append-only `CHANGELOG.md`,
   archived sprint records, dated audits and plans) and are declared in
   `.guardrails/doc-length-exemptions.json` with a scope and a reason each —
   exempted from *the cap*, never from *the gate*.

**Evidence.** `scripts/test_check_doc_length.py` — **11/11** red-on-drift cases
(over-limit without exemption fails; at-cap 500 passes; declared exemption
passes; stale exemption fails; exemption for a deleted file fails; missing
reason fails; bogus scope fails; duplicate fails; empty scan fails;
unreadable manifest fails; missing manifest is strict). Link checker mutation
contract re-verified against the same fixture the mutation-kill harness uses
(`internal/mutationkill` `TestDocsGateCatchesBrokenInternalLink`): clean tree
exit 0, injected `./missing.md` exit 1. Both new steps run in
`documentation-check.yml` on push and PR; `python3 scripts/test_check_doc_length.py`
is the red-on-drift companion the harness requires.

**No gate weakened.** The workflow gained an unfiltered push trigger and two
blocking steps; the advisory sections job was de-escalated from a silent pass to
an explicitly labelled advisory (it never failed the build and never could).
Named limits: reference-style link definitions (`[id]: path.md`), angle-bracket
destinations containing spaces, and HTML `<a href>` are not parsed by the link
checker — none occur in the tree today; the cap counts bytes-to-newline like
`wc -l`.

### R19-12 — Nonzero test floor and classification

A checked-in module/package inventory MUST declare each required package,
test command, positive minimum count and applicability condition before branch
protection is enabled. `mcp-server` and `cmd/team-cli` run tests and builds;
`examples/go` runs its tests when present, and a module with no tests is
explicitly `SKIP` only if the maintainer reviews a documented illustrative-only
status and another contract test covers its build. A missing toolchain,
discovery error, missing report or unclassified module is `NOT_RUN`, never
`SKIP`. A command that discovers zero tests where a positive floor is declared
is non-releaseable. The final report MUST
show PASS/FAIL/SKIP/NOT_RUN per row, the reason for every SKIP, and test counts;
there is no implicit green default.

### R19-13 — Runner trust and repository isolation

CI jobs use the repository variable `CI_RUNNER_LABELS` as a JSON array of
runner labels, defaulting to `["ubuntu-latest"]` when unset. The lab sets it
to `["self-hosted","Linux","X64","guardrails-ci-host-a"]`. Local execution uses
the same repository-owned checks without a GitHub runner. The repository owner
controls the runner variable; workflow inputs and pull request content MUST NOT
select runner labels.

Same-repository pull requests MAY run on a self-hosted fleet only when every
job carries a fork guard evaluated before runner assignment. Fork PR code MUST
NOT reach the self-hosted fleet, and `pull_request_target` MUST NOT be used.
Self-hosted jobs MUST be repo-scoped and isolated: clean checkout, no
cross-repository workspace/artifact/cache/credential reuse, least-privilege
token, no production credentials, bounded concurrency, and post-job cleanup.
A runner label alone is not isolation evidence. Release acceptance MUST include
an isolation probe or recorded host attestation for the selected runner.

The fork guard is a job-level `if:` that GitHub evaluates before it assigns a
runner:

```yaml
if: github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository
```

A fork PR therefore matches no job and nothing is dispatched to the private
pool. The guard is required on *every* job of a workflow that declares
`pull_request`, because one unguarded job is enough to run contributor code on
the host. `scripts/check_runner_isolation.py` enforces this along with the
routing, reuse and non-vacuity rules.

### R19-14 — Path-filter safeguards

A path filter MAY select a narrower fast suite only when a dependency manifest
maps changed paths to every affected gate. Security, secret, registry,
deployment/readiness, package inventory, and test-floor checks MUST run on every
protected push and release candidate. A workflow edit, script/tool change,
configuration/schema/migration change, shared handler, auth/route/transport
change, dependency-file change, or uncertain path MUST select the full matrix.
A filter error, missing diff, shallow checkout, or unclassified path is
`NOT_RUN`/FAIL, not an automatic skip.

**Enforced (2026-10-19).** `scripts/check_mandatory_rows.py` (self-test
`scripts/test_check_mandatory_rows.py`, 18 cases) asserts three properties and
is wired into `regression-guard.yml`. **Filter discipline:** no workflow may
declare `paths:` or `paths-ignore:` — narrowing is permitted only behind a
dependency manifest mapping changed paths to every affected gate, which a
`on:`-level filter cannot express, so a filter is refused rather than assumed
sound; `.guardrails/mandatory-ci-rows.json` declares the full-matrix escalation
list and a missing or empty required path class is a violation. **Reachability:**
every mandatory class (security, secret, registry, deployment-readiness, package
inventory, test floor) must resolve to an existing step in a workflow triggered
by a protected push — a step living only in a `pull_request`-only workflow is a
VIOLATION, which was a live defect when this gate was written. **Event-correct
diffing:** a `run:` block may not hardcode a base ref its own triggers contradict,
and may not narrow to a single tip commit when the real diff fails.
`scripts/changed_files.sh` and `scripts/changed_commits.sh` replace the previous
one-line diff, deriving the range from the event and **failing** when it cannot
(an empty change set is never reported as clean).

Three defects were live in `guardrails-lint.yml` when measured: it ran **only**
on `pull_request` (so no protected push ever executed its rows), it diffed
against a hardcoded `origin/main` while also triggering on `develop`, and its
`|| git diff --name-only HEAD~1` fallback silently scanned the tip commit when
the real diff failed. Its `check-forbidden-files` job also passed **glob**
patterns to **`grep -E`**: `*.pem` / `*.key` are undefined leading-`*`
expressions (grep warns), and `.env` as an ERE matched `docs/.env.example`,
`src/config.env.md` and `.envrc` — refusing `.env.example`, the exact file the
job's own failure text tells contributors to use. Replaced by
`scripts/check_forbidden_files.py` (basename-exact, 16-case self-test).

### R19-15 — Immutable workflow and image provenance

Required workflow actions MUST use reviewed full commit SHA references, and
release/base images MUST use immutable digests. A test validates workflow
references and the built image's recorded/executed digest at the exact commit;
a mutable tag, unknown action SHA, omitted identity, or unreviewed update is
FAIL. Fork PR jobs receive no deployment credentials or private-runner access.

### R19-16 — Release and rollout contract

A release MUST fail on any FAIL, NOT_RUN, unresolved real secret finding,
unauthorized side effect, missing required row, stale-SHA evidence, broken link,
Markdown over 500 lines, zero-test floor, package omission, readiness failure,
registry fallback, Windows-only failure without supported rerun, or unexplained
SKIP. Green unrelated checks cannot override a failed security row.

Rollout is staged: (1) implement external required-check names and report-only
classification without changing authorization behavior; (2) add deterministic
positive/negative fixtures and mutation kill tests; (3) run the full matrix on a
non-production environment and the same-repository PR path on the fleet behind
the fork guard; (4) prove CI-HOST-A repo isolation on the fleet; (5) enable
branch/release blocking for the exact commit; and
(6) observe one complete release cycle before tightening defaults. Rollback is to
the last known-good restrictive gate configuration; if gate integrity is unknown,
stop protected traffic rather than restoring permissive fallback.

## 5. Acceptance test record

Before declaring Phase 0 complete, the evidence bundle MUST include:

1. The exact commit SHA and matrix manifest showing every row and result class.
2. Positive/negative web and MCP results with side-effect assertions.
3. Mutation-kill results proving each named bypass changes PASS to FAIL.
4. Registry-invalid, secret-leakage, SSRF, CORS/proxy, readiness/migration, and
   static-asset reports with deterministic fixture identifiers.
5. Full-history scan result, detector/location/severity disposition, and proof that
   no real finding is suppressed.
6. Per-module Go and Python discovery/execution counts, build results, runner and
   tool versions, and explicit handling of Windows-only failures.
7. Documentation link/line report, including this file's line count.
8. Workflow action full-SHA and image-digest provenance report at the audited
   commit, with a mutation fixture that changes one pin to a tag and fails.
9. Hosted PR/fork evidence, trusted-main CI-HOST-A isolation evidence, and cleanup
   confirmation; the maintainer records external required-check settings.

These requirements are proposed review criteria. Where a row is not enforced,
this specification does not assert that CI implements it. No workflow file is
changed by this specification.

