<!-- spec: MULTI-INSTANCE-REVOCATION-EVIDENCE-01 -->
# ops03 — multi-instance revocation drill (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (the lab host —
the fleet constraint: every canary/deployment/drill runs on LAB-HOST-3–LAB-HOST-5) ·
**Drill script:** `/home/ci-user/ops03-drill.sh`.

## Task 1 — the topology, the distribution path, the failover path, the bound

| Item | Value |
|---|---|
| Replica topology | **two serving instances** — `r03-a` (127.0.0.1:18150) + `r03-b` (127.0.0.1:18151), the same image + config |
| Registry distribution path | the **shared credential registry file** (bind-mounted into both instances) + the in-place reload (the 15s `RevocationReloadInterval` tick — `ReloadOnce` re-reads the source; the previous validated snapshot stays in force on a failed reload) |
| Failover path | the client re-routes to the surviving instance (the drill stops r03-a and observes r03-b) |
| Propagation bound | the reload interval (15s) — a revocation is visible on every instance within one tick of the source change |
| Test plan approval | the isolated plan (the drill host + the synthetic credentials + the shared registry) — the owner approval is the plan's accountable sign-off |

**The deployment gauntlet (recorded):** the registry file is a secret source
(R17-06 — mode 0600 + the 65532 nonroot owner — the chmod must run as the
owner or root); `WEB_ENABLED=false` cancels the process (the web goroutine's
early return cancels the context — the drill keeps it true).

## Task 2 — the revocation drill

**The synthetic credentials** (the registry, both with `expires_at`
2027-01-08): `cred-target` (ops03-target, mcp:read/validate/mutate,
developer) + `cred-unrelated` (ops03-unrelated, mcp:read) — synthetic tokens,
HMAC verifier digests (no raw material in the record).

**The sequence (2026-12-09T21:31:04Z flip):**

| Step | Observation |
|---|---|
| Pre-revocation | A-target=**200**, B-target=**200**, A-unrelated=**200** — both instances serve both credentials |
| The flip | `cred-target` → `revoked: true` (the file rewrite; 21:31:04Z) |
| The poll (2s steps) | t+2..t+10s: A=200 B=200; **t+12s: A=401 B=401** |
| **The measured bound** | **≤12s** — both instances denied on the SAME tick after the flip (within the 15s interval) |
| Unrelated after revocation | A-unrelated=**200** — the unrelated credential unaffected |
| Failover (stop r03-a) | B-target-after-failover=**401** — the surviving instance denies; B-unrelated=**200** — the unrelated unaffected on the failover path |

**Access denied within the bound on every serving instance** ✓; **the
unrelated test credential unaffected** ✓; **the failover path observes the
revocation** ✓.

## Task 3 — the record

| Item | Value |
|---|---|
| Image | `guardrail-mcp:tpl53-drill` — `sha256:4765d402cf3fa69c…` (source revision `5c6c5d4`) |
| Registry file | `/home/ci-user/tpl53-registry-shared/registry.json` — post-flip sha256 `f36ff37530325aeb8a794df5a3f81edb783729621cc1f25520f6dd3995005a33` |
| Topology | r03-a (:18150) + r03-b (:18151), shared registry + shared postgres/redis |
| Timestamps | flip 2026-12-09T21:31:04Z; bound observed t+12s |
| Measured bound | ≤12s (both instances, same tick) |
| Result reference | this record (redacted) |
| Credential material | **synthetic only** — the tokens are synthetic (`ops03-target-token`/`ops03-unrelated-token`); the registry stores the HMAC verifier digests; no live credential material is retained (the drill's tokens live in the host's /tmp scratch, not the record) |

## The teardown

r03-a + r03-b + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed;
zero drill containers remain on lab-host-4.