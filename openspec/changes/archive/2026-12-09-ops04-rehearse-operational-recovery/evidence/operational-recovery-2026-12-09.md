<!-- spec: OPERATIONAL-RECOVERY-REHEARSAL-01 -->
# ops04 — operational recovery rehearsal (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (the isolated
staging host — the fleet constraint: every canary/deployment/drill runs on
LAB-HOST-3–LAB-HOST-5).

## Task 1 — the topology, the objectives, the handling

| Item | Value |
|---|---|
| Isolated staging topology | the lab-host-4 drill stack: postgres:16-alpine + redis:7-alpine + `r04-drill` (guardrail-mcp:tpl53-drill, source `5c6c5d4`, image `sha256:4765d402…`), local profile + the isolated-local-bridge attestation |
| Recovery objectives (measurable) | ordered migrations complete; readiness reached; drain graceful; backup restorable; integrity verified; recovery-ready |
| Stop conditions | a migration failure (ON_ERROR_STOP), a readiness timeout, a restore integrity mismatch |
| Data handling | **synthetic data only** — the schema + the ledger (no live credential material; the registry/credentials stay in the host scratch) |
| Responsible operators | the lead (the rehearsal run; the operator roles are the drill's accountable) |

## Task 2 — the rehearsal (the measured outcomes)

| Step | Measured outcome |
|---|---|
| **Ordered migrations** | 001→019 applied in order over the fresh database — **3s**; the ledger at **19/19** |
| **Readiness** | the server start → **READY at t+1s** (the health/ready probe through the container network) |
| **Drain** | SIGTERM → `Shutdown signal received` → `Server stopped gracefully` — **0s** (the graceful drain: web + MCP shutdown, db/redis close) |
| **Backup** | `pg_dump` — **55674 bytes** — sha256 `5e0f84bca5068add1cf86fe3fd9a461d756a7a23d6667de93ec48a6c77246b14` |
| **Wipe** | DROP DATABASE (FORCE) + recreate — the public tables drop to **0** |
| **Restore** | `psql < dump` — **1s** |
| **Integrity** | the ledger **19/19** + **22 public tables** restored ✓ |
| **Recovery (operator-controlled)** | the server restart against the restored database → **RECOVERED-READY at t+1s** (the schema gate passes over the restored schema) |

**The rollback/recovery path**: the wipe + restore + restart IS the
operator-controlled recovery (the database rolled back to the backup state;
the server recovered against it — readiness within 1s). The ordered
migrations + the readiness/drain + the backup/restore + the recovery are the
four rehearsal legs, each measured.

## Task 3 — the review

| Item | Value |
|---|---|
| Image/config revisions | guardrail-mcp:tpl53-drill (`sha256:4765d402…`; source `5c6c5d4`); the local profile + the attestation |
| Timestamps | 2026-12-09 (the rehearsal window; the drain log 21:32:48Z) |
| Gaps + remediation owners | **no gaps found** — every leg met its objective (migrations 3s, readiness 1s, drain graceful, restore 1s, integrity 19/19 + 22 tables, recovery-ready 1s). The recorded remainders: the recovery objectives' approval (the owner sign-off on the objectives) + the rehearsal's repetition cadence (the operator roles) |
| The redacted reference | this record (tied to the image + config revisions above); the backup file + the drill script removed at teardown (the synthetic data handling) |

## The teardown

r04-drill + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed; the
backup file + the drill script removed; zero drill containers remain.