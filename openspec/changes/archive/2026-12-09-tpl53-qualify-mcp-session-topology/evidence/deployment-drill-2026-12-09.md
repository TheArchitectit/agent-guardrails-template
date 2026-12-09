# tpl53 — isolated deployment drill (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 · **Task:** 1.3
(the isolated deployment drill) + the 2.1 review evidence.

## The topology

| Element | Value |
|---|---|
| Network | `tpl53-drill-net` (bridge) |
| Database | `postgres:16-alpine` (`tpl53-pg`), DB `guardrails` |
| Cache | `redis:7-alpine` (`tpl53-redis`, requirepass) |
| Server | `guardrail-mcp:tpl53-drill` (`tpl53-drill`) — **distroless/static:nonroot**, USER 65532:65532 |
| **Image digest** | `sha256:4765d402cf3fa69c5239dabb04fec6e933873e953ba972a35950d7c1fb1414f5` (built 2026-12-09) |
| **Source revision** | agent-guardrails-template `5c6c5d4` (fresh depth-1 clone; built with `deploy/Dockerfile`, golang:1.26.11-alpine pinned) |
| **Profile** | `DEPLOYMENT_PROFILE=local` + `DEPLOYMENT_BIND_ATTESTATION=isolated-local-bridge` + `MCP_BIND_HOST=0.0.0.0` (the attestation is what the local profile requires for the wildcard bind in a container) + `WEB_ENABLED=true` |
| Credential registry | `CREDENTIAL_REGISTRY_FILE=/registry.json` (host-mounted, `:ro,z`) + `CREDENTIAL_VERIFIER_KEY` (256-bit) — one record: `drill-operator`, role `developer`, scopes mcp:read/validate/mutate, resources `*`, **expires_at 2027-01-08** (R17-10: within 90 days) |
| Legacy surface | `MCP_API_KEY` (the development path, retained per the profile's legacy-acceptance policy) |
| Ports | 127.0.0.1:18080→8080 (MCP), 127.0.0.1:18081→8081 (web; loopback-bound in-container) |

## The deployment gauntlet (recorded — each a production-relevant finding)

1. **R17-06 secret set**: `IDE_API_KEY` + `JWT_SECRET` required at config load;
   the API-key policy requires a mix of upper/lower/digit.
2. **The local profile rejects the wildcard bind** — `DEPLOYMENT_BIND_ATTESTATION=
   isolated-local-bridge` is the required companion (the compose example's own
   posture).
3. **The schema gate owns the migration job**: startup refuses a below-version
   schema ("the migration job owns schema changes; startup never applies
   them"). Migrations 001–019 applied in order (the golang-migrate CLI's
   bookkeeping table collides with 007's `schema_migrations` shape — the
   checksum column; the ordered psql apply + the ledger rows 1–19 is the
   drill's migration path).
4. **The registry env name is `CREDENTIAL_REGISTRY`** (the field name is
   `CredentialRegistryJSON` — the env var is not the field name; the first
   attempts passed the field name and the registry read unconfigured — the
   readiness endpoint's `credential_registry SKIPPED registry_not_configured`
   is what named it).
5. **The verifier key needs ≥128 bits of entropy** (Spec 16 Sec. 4) — a
   guessable string key fails the load.
6. **`expires_at` is required on records** (R17-10: new credentials expire
   within 90 days).
7. **The file registry**: SELinux `:z` (RHEL bind), **POSIX mode 0600** (the
   secret-file policy refuses group/world-accessible sources), and **owner
   65532** (the distroless nonroot runtime can't read a ci-user-owned 0600
   file — chown via a root container).
8. **Serve fails closed**: a configured-but-unloadable registry refuses the
   MCP start (the fail-closed contract, exercised for real).

## The scenarios

### S1 — restart / reinitialization

1. `guardrail_init_session` (registry identity, user `drill-a`) →
   **T_A = `720a215c62361f3becf83211f4e6281fd3800b585f8c59be`**.
2. `guardrail_verify_file_read` T_A → `valid: true, "File has not been read"`
   (the session is live).
3. **`docker restart tpl53-drill`** → Up.
4. `guardrail_verify_file_read` T_A → **`"Session not found or expired"`** —
   the process-local session map is fresh; the old token is unknown.
5. Re-init → **T_A2 = `cfb0bc4c2e1c00244306f5333105b8bd3ab423a0c2731601`** →
   verify → `valid: true`.

**The restart contract: replacement requires fresh initialization — proven.**

### S2 — identity separation

- **Legacy identity** (`MCP_API_KEY`, legacy class `mcp` = read/validate):
  - `guardrail_init_session` → **`permission denied`** (ActionMutate — the
    legacy class does not carry Mutate).
  - `guardrail_verify_file_read` T_A2 → `valid: true` (the Read class may
    consume a session).
- **Registry identity** (`drill-operator`, role developer, mcp:mutate):
  init_session → session created ✓.

**The separation: the legacy class is read/validate (session-read yes,
session-create no); the registry principal's role/scope carry Mutate —
the two identities enforce different action classes on the same surface.**

### S3 — revocation / expiry / mode-specific routing

- **In-place revocation**: the file registry flipped to `revoked: true`
  (root container write) → the 15-second reload tick reloaded → a fresh
  `guardrail_init_session` with the registry token → **`unauthorized`
  (HTTP 401)** — the revoked credential denies within the propagation
  bound, in place, no restart.
- **Expiry**: `lookupSession`'s expiry check + `sessionTTL` (8h) + the
  `TestSessionLifecycle` fixture (valid / unknown / expired / no-expiry /
  pruning — the process-local control).
- **Mode-specific routing**: the single-instance local profile — stateless
  transport (`server.WithStateLess(true)`) with application-level sessions;
  all traffic routes to the single instance; the 1.2 preflight rejects a
  profile whose replica/routing configuration contradicts its session mode
  (the 2026-12-01 receipt).

## The teardown

`tpl53-drill` + `tpl53-redis` + `tpl53-pg` removed; `tpl53-drill-net`
removed; zero tpl53 containers remain.

## 2.1 — the review

The three scenarios' evidence (above) + the 1.1/1.2 receipts (the source-
pinned inventory + the preflight rejection) + the gates (pytest 79/2/28;
openspec validate --all --strict; the DevGate scans at the head) + the
standing second-party qualifier (the nightly fleet drift-scan + internal-id
scrub). The scenario-3 identity binding is evidenced: the revoked credential
denies the exact principal that issued it (the in-place 401 above).