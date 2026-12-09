# Tasks

## 1. Establish dated audit evidence

- [x] 1.1 Add a repeatable lockfile-backed audit procedure for Pi and VS Code and verify it records date, lockfile identity, tool version, and separate `npm audit` and `npm audit --omit=dev` results. The current QA-04 update evidence is [2026-11-27](evidence/2026-11-27/audit.md).
- [x] 1.2 Record a maintainer disposition for each reported package entry and verify that the record distinguishes development-only results from runtime results without inferred reachability.
  — **RECORDED 2026-12-09**: all 12 reported entries dispositioned in
  [evidence/2026-12-09/audit-dispositions.md](evidence/2026-12-09/audit-dispositions.md)
  — the runtime-only audits prove 0 runtime entries on both packages (the
  dev-only vs runtime distinction); cross-spawn (critical, both) + minimatch
  FIXED (non-major); the 9-entry eslint toolchain chain DEV-ONLY/DEFERRED to
  the eslint major window (the named gate stays red on the dev tree by
  exactly those nine — the recorded expected state).

## 2. Integrate review

- [x] 2.1 Add the dated audit record to the release review process and verify a release checklist links to the record and captures disposition.

QA-04 VS Code packaging evidence is recorded in
[the 2026-11-27 candidate note](evidence/2026-11-27/vscode-package.md).

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — task 1.2 (per-entry maintainer dispositions) is open; the named audit gate is currently red on the development tree.

- Task 1.1: VERIFIED — `scripts/audit-javascript-dev-dependencies.mjs` present; dated records in `evidence/2026-11-25/` and `evidence/2026-11-27/` (baseline `ec06a4c`, Node 22.20.0 / npm 10.9.3) carry date, lockfile identity, tool versions, and separate full / `--omit=dev` results.
- Task 2.1: VERIFIED — release-review checklist at `docs/releases/INDEX.md:48-52` links the repeatable procedure and dated report and requires a dated disposition per package row.
- Task 1.2: NOT_RUN — no per-entry disposition record. `bash tests/regression/test_vscode_packaging_dependency_audit.sh` re-run 2026-12-04 exits 1: `npm audit --omit=dev` reports 0 vulnerabilities while the full tree reports 11 advisories (1 low, 9 moderate, 1 critical). The runtime/dev split reproduces; dispositions are owed before these records are release evidence.
- Capability spec published (delta consumed): `openspec/specs/javascript-dependency-advisory-review/spec.md` (PARTIAL: EXERCISED 1, NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
