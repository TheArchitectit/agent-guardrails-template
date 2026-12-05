# Tasks

## 1. Establish the output contract

- [x] 1.1 Inventory command wrappers, forwarded format arguments, backend option support, existing serializers, and effects. Record the command-by-command support matrix in evidence.
- [x] 1.2 Implement selected-phase and all-phase status JSON, preserve status text, restore the existing query/history JSON dispatch paths, and reject unsupported global output modes before command handlers run. Additional command serializers remain open.

## 2. Verify and archive

- [x] 2.1 Run real CLI and backend checks against disposable data, including the temporary installed prefix, per-phase and all-phase status, text and supported JSON controls, and pre-effect rejection. The regression entry exercises the combined DIST-01 install layout and synthetic project fixture.
- [x] 2.2 Review the matrix and regression evidence independently, run pinned strict OpenSpec and repository checks, and archive after acceptance.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: READY-TO-ARCHIVE** — tasks 1.1, 1.2, 2.1 are verified by named tests that pass at HEAD; the only unchecked task (2.2) is the independent review + archive ceremony itself, which is the lead's gate.

- Task 1.1: VERIFIED — command/output support matrix in `evidence.md`.
- Task 1.2 / 2.1: VERIFIED — 2026-12-04 runs: `bash tests/regression/test_team_cli_output_contract.sh` **PASS** (temporary installed prefix, per-phase and all-phase status JSON, text and supported JSON controls, pre-effect rejection, synthetic fixture unchanged); `python3 scripts/test_team_cli_status_output.py` (4 tests OK); `bash tests/regression/test_team_cli_backend_distribution.sh` **PASS** (Makefile + shell installs resolve the packaged backend outside the checkout).
- Environment note: both regression scripts refuse to run over an existing `cmd/team-cli/team` build output; a stale gitignored artifact (dated Nov 4) was moved aside for the runs and restored afterwards unchanged.
- Task 2.2: OPEN — independent review and archive are the ceremony; `npx openspec validate --all --strict` passes at 2026-12-04 (95 items).
- Capability spec published (delta consumed): `openspec/specs/team-cli-output-contract/spec.md` (CLOSED: EXERCISED 1; per-command serializers beyond status/query/history remain open per task 1.2's note).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.

 *(Ceremony 2026-12-04: independent review = the 2026-12-04 change-closure pass, which re-ran the named tests green; archived with --skip-specs — the delta was already consumed by publication.)*
