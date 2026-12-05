# Tasks

## 1. Prepare isolated cold-start acceptance

- [ ] 1.1 Select a separate authorized Windows host or VM and unique user-local state root. Verify the launcher's fixed project name has no existing pilot containers, env file, or volumes; do not override `COMPOSE_PROJECT_NAME` or inspect the original laptop stack.
- [ ] 1.2 On that host, verify Docker Desktop is stopped and the configured `desktop-linux` context targets the local Windows named pipe while the Linux engine is unavailable. Define secret-safe continuity comparison, stop conditions, and cleanup before launcher invocation.

## 2. Run and review acceptance

- [ ] 2.1 Invoke the exact pinned launcher without parameters from the cold state; record Desktop process start, context/engine readiness within five minutes, source revision, synthetic credential-file properties, Compose policy, and application readiness without recording credential values.
- [ ] 2.2 Run the documented volume-preserving teardown without `--volumes`, then invoke the same parameterless launcher; verify credential continuity and named-volume persistence without printing/storing credentials.
- [ ] 2.3 Independently review the redacted evidence, confirm no original pilot resource changed, and link the evidence to both TPL-43 requirement rows.

## Workflow follow-up

Do not close this change based on TPL-39 startup/restart evidence alone. Keep it open until an authorized separate-host cold process-start and persisted-restart run is reviewed.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.3 are all unchecked; the required separate-host cold-start acceptance has not run.

- Tasks 1.1–2.3: NOT_RUN — the acceptance requires a separate authorized Windows host/VM (stopped Docker Desktop, unavailable `desktop-linux` engine, clean fixed-name project state) followed by a persisted restart. No such run is recorded; per the package's workflow follow-up, TPL-39 startup/restart evidence alone must not close this change. Availability of a separate authorized host is itself unverified from this tree.
- Delta publication: DEFERRED (see status note in `specs/local-docker-compose-pilot/spec.md`) — MODIFIES two canonical requirements whose acceptance runs are exactly the work this change still owes.
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
