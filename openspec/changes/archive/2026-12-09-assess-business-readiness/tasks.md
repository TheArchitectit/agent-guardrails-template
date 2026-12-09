# Tasks

## 1. Pin and reconcile the source

- [x] 1.1 Read project navigation and safety instructions; inspect current
  enterprise docs, platform baseline, OpenSpec index, active plans, and source
  handoffs.
- [x] 1.2 Pin the review to remote default SHA
  `a445b55715f5ca5d90ea8b3100bf832c048fe000` and inspect current native push
  workflow runs. Record the successful workflows and the Release Coverage
  failure at that exact revision.
- [x] 1.3 Reconcile the repository's 68-spec index, current OpenSpec ownership,
  the release-tag identity, and the December 2 CI-owner snapshot; label all
  historical receipts as historical.

## 2. Produce the business-readiness record

- [x] 2.1 Publish the source-backed gap analysis with a bounded decision,
  current evidence, actual risks, required roles, and routes to existing
  proposal/sprint owners.
- [x] 2.2 Define qualification dependencies, exit criteria, and separate
  producer, independent witness, lead, and adopter-owner handoffs.
- [x] 2.3 Add a normative spec delta for revision-bound claims, open owner
  decisions, and fail-closed readiness disposition. Do not duplicate existing
  deployment, runtime, or CI qualification behavior.

## 3. Exercise and independently review

- [x] 3.1 Record a structured positive **synthetic contract rehearsal** with
  every required control PASS and a simulated owner receipt bound to the exact
  source/artifact/profile/scope. The rehearsal supports only the expected
  scoped disposition; it is not real owner approval, runtime evidence, or
  adopter acceptance. The five prepared contract cases were replayed; broader
  source/catalog review remains open under 3.3.
- [x] 3.2 Record negative cases for missing owner/environment, stale CI or
  artifact receipt, skipped/unavailable control, and advisory-only client
  coverage; each must stay `NOT_RUN`/`UNPROVEN` and block acceptance. Attach
  the structured case record and reviewer verdict in
  `acceptance-record.md`; no runtime feature is introduced by this package.
- [x] 3.3 A separate reviewer verifies catalog counts, every active package
  route, CI run identities/outcomes, the current release/tag mismatch, and the
      **REVIEWED 2026-12-09** (the dispatched review session, the exact SHA
      8df0290): the catalog counts CONSISTENT (68/68, 1 active, 65 archived);
      the routes CONSISTENT (the full route; 11 tasks, 3 open); the CI
      identities EXPECTED (the head runs present; Release Coverage fails by
      design); the tag MISMATCH by design (38 commits past annotated v3.8.20);
      the evidence boundary CONSISTENT (38 CLOSED / 4 OPEN / 26 no-status; the
      INDEX staleness flagged + reconciled). [evidence/s4-terminus-closeout-2026-12-09.md](evidence/s4-terminus-closeout-2026-12-09.md)  evidence-class boundary against the exact source SHA.
- [x] 3.4 Run `openspec validate assess-business-readiness --strict`,
  `openspec validate --all --strict`, and the repository's relevant
      **RUN 2026-12-09**: the package scope valid; --all 69/69; the doc-links
      OK (1960/1960 — after the archive-move reconciliation); the manual index
      reconciliation (the 68 specs enumerated + the 42 Status rows re-derived
      + the summary recomputed + the jetbrains entry restored). [evidence/s4-terminus-closeout-2026-12-09.md](evidence/s4-terminus-closeout-2026-12-09.md)  documentation and package checks. Reconcile the manual OpenSpec index using
  the procedure in `acceptance-record.md` (this repository has no
  `scripts/spec_index.py`). Record actual results; do not mark tasks complete
  based on planned commands.
- [x] 3.5 Lead reconciles independent findings. Keep production readiness
  unaccepted until the adopter's required evidence and owner decisions exist.
      **RECONCILED 2026-12-09**: the five gate families (the shared Verify
      approved AIGGP step — the tracked-gitlink expectation vs the gitignored
      fixture, the pin-ownership territory — pre-existing, recorded); the
      Release Coverage (the tag gate — v3.8.21); the INDEX staleness (14 specs
      re-derived); the open specs (the four owner/host-gated records).
      Production readiness stays unaccepted until the adopter evidence/owner
      decisions exist. [evidence/s4-terminus-closeout-2026-12-09.md](evidence/s4-terminus-closeout-2026-12-09.md)