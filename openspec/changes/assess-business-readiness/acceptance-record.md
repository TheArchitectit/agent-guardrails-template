# Business readiness acceptance record

**Candidate source:** `a445b55715f5ca5d90ea8b3100bf832c048fe000`
**Status:** `NOT_RUN` for acceptance-case replay.
**Purpose:** The producer drafted the gap analysis and this record format.
The independent reviewer must replay each case and replace `NOT_RUN` only with
its own verdict and evidence.

| Case | Input | Expected result | Observed result | Reviewer verdict |
| --- | --- | --- | --- | --- |
| Positive synthetic contract rehearsal | `source_sha=a445b55715f5ca5d90ea8b3100bf832c048fe000`; `artifact_digest=sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`; app `sample-guardrails-consumer`; config `policy-pack=sample-v1; client=sample-mcp-client`; profile `isolated-staging`; scope `synthetic prompt review; no customer data; no external effect`; consumer surface `sample MCP client`; required controls: `policy-load=PASS` (hermetic fixture `fixture://policy-load/sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb`) and `deny-on-policy-block=PASS` (hermetic fixture `fixture://deny/sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc`); simulated owner receipt `SIM-DEC-001`, decision `ACCEPTED`, same scope/config/profile/source/artifact, role `simulated-adopter-service-owner`, date `2026-12-05`, status `SIMULATED_NOT_REAL_APPROVAL`. Every value and receipt is invented test data. | A readiness statement may be accepted only for this exact app, artifact, configuration, client surface, profile, and synthetic no-effect scope because the required controls pass and the simulated owner receipt matches that scope. State that this is contract rehearsal only: it proves no real owner approval, runtime control, or adopter acceptance. | `NOT_RUN` — no independent replay yet | `NOT_RUN` |
| Negative: owner or environment missing | Current evidence does not name an adopter owner/profile for production use. | `NOT_RUN`; report names the missing role/input; no production acceptance. | `NOT_RUN` | `NOT_RUN` |
| Negative: CI-only / stale artifact | Current `a445b557` push has a Release Coverage failure because `HEAD` is later than tag `v3.8.19` at `afc1d48`. | CI result is limited to its exact source SHA; the tag mismatch blocks a release claim. | The native run records the source/tag mismatch; checklist replay remains `NOT_RUN`. [Run 47535817115](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817115). | `NOT_RUN` |
| Negative: skipped/unavailable required control | Existing OpenSpec includes required scenarios that remain OPEN/NOT_RUN, including production profile, recovery, policy activation, and external consumer verification. | Keep the use unaccepted and name each missing requirement/owner. | `NOT_RUN` | `NOT_RUN` |
| Negative: advisory-only client presented as blocking | README says advisory client setup does not block an agent; CI/platform tasks list client routes with mixed maturity. | Keep the client scope advisory/unqualified unless that exact host hook has a blocking contract receipt. | `NOT_RUN` | `NOT_RUN` |

## Auditor instructions

Record the actual structured input, exact source SHA, linked owner package,
receipt digest or URL, expected and observed disposition, and case-specific
verdict. Re-run no external or production action. If evidence cannot be
obtained, preserve `NOT_RUN` and identify the owner/dependency. The auditor
must be separate from the producer writer.

The positive row is a synthetic rehearsal with a simulated, scope-matched
owner decision receipt. It demonstrates the record shape and limited expected
disposition; it is not real approval, a test result, or proof of runtime
controls. Independently replay the record contract before recording a verdict.
This repository has no `scripts/spec_index.py`; do not cite or invoke that
nonexistent check. Its index procedure is manual: enumerate
`openspec/specs/**/spec.md`, reconcile full paths and per-file statuses to
`openspec/INDEX.md`, run native OpenSpec validation, and check internal links
with `bash scripts/check-doc-links.sh .`.
