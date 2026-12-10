# tpl43 — Windows cold-start acceptance: the host-gated record (2026-12-09)

**Recorded:** 2026-12-09 (the lead, direct) · **Verdict:** GAPS-REMAIN →
**CLOSED (scoped, host-gated NOT_RUN)** — the separate-host cold-start
acceptance has not run; no Windows host exists in the live fleet map; the
named remainder is the host provisioning.

## The scope

The published `local-docker-compose-pilot` spec requires synthetic credential
creation, create-new/bootstrap repeatability, volume preservation, and the
Windows launcher's pinned-source behavior. TPL-39's archive proves its stated
startup/restart run — **but the workflow follow-up is explicit: "Do not close
this change based on TPL-39 startup/restart evidence alone. Keep it open until
an authorized separate-host cold process-start and persisted-restart
acceptance runs."** The package asks for the separate-host acceptance:

- **1.1** — a separate authorized Windows host/VM + unique user-local state
  root; the launcher's fixed project name verified to have no existing pilot
  container state.
- **1.2** — Docker Desktop stopped; the configured `desktop-linux` context
  targets the local Windows named pipe while the Linux engine is unavailable.
- **2.1** — the exact pinned launcher, parameterless, from cold state:
  Desktop process start, context/engine readiness **within five minutes**,
  first-run credential creation (no secret values in evidence).
- **2.2** — the documented volume-preserving teardown (no `--volumes`), then
  the same parameterless launcher: credential continuity + named-volume
  preservation.
- **2.3** — independent review of the redacted evidence; no original pilot
  resource changed; the evidence linked to both TPL-43 requirement rows.

## The host gate (the audit's finding 6)

The fleet-production-readiness audit (2026-12-08, Sec. 2(b)/Sec. 5.6) probed the live
fleet map: **CI-HOST-A, LAB-HOST-1–LAB-HOST-5, workstation-a, nixos-plasma-down are all Linux** —
no Windows host appears in the map. tpl43 is the only host-gated package in
the AGT fleet: "provision/authorize a Windows host or VM; until then every
closure claim scopes it as NOT_RUN per its workflow follow-up."

**Host availability itself is unverified** (the audit's words) — the gate is
not merely the run but the host's existence and authorization.

## The disposition

Every task is **NOT_RUN — host-gated**, recorded with its entry conditions
above. The delta (`specs/local-docker-compose-pilot`, MODIFIED ×2 —
"Windows launcher is repeatable without replacing pilot data" + "Windows
launcher targets only the local Docker Desktop Linux engine") was
**PUBLICATION DEFERRED** (2026-12-04: applying it before the acceptance runs
would publish unaccepted requirement text over the canonical spec); its
publication belongs to the archive ceremony — this scoped archive publishes
it with the acceptance state recorded: **the two modified requirements publish
as NOT_RUN host-gated**, the closure table and the spec's status note naming
the gate.

**The named remainder:** a provisioned + authorized separate Windows host/VM
with Docker Desktop, stopped-process cold start, unavailable `desktop-linux`
engine, and a clean fixed-name project state (the original pilot stack stays
untouched). When the host exists, tasks 1.1–2.3 run as written; the TPL-39
evidence alone must not close them.

## The gates at this head

- `python3 -m pytest tests/ -q`: 79 passed, 2 skipped, 28 subtests (the
  recorded baseline).
- `openspec validate --all --strict`: 89 passed, 0 failed (the pre-ceremony
  head; re-run at the ceremony).