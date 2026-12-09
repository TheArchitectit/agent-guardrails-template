# dep02 — production guide reconciliation (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Guide:**
`mcp-server/deployment-guide.md` (the 2026-08-15 manual commands → the
reconciled guide, 397 → 487 lines).

## Task 1 — the command trace

Each production command traced to its current implementation + supported
profile, recorded in the guide's reconciliation section:

| Guide command | Current implementation | Profile | Superseded |
|---|---|---|---|
| `BIND_ADDR` sed (Quick Deploy) | the bind posture: MCP_BIND_HOST/WEB_BIND_HOST + DEPLOYMENT_PROFILE + DEPLOYMENT_BIND_ATTESTATION (the container-wide bind allowed only on the attested isolated local bridge) | local (attested)/tailnet/public | the sed → the bind-attestation env set |
| `openssl rand` 5-value generation | the R17-06 secret set (8 values + EVIDENCE_PRIVATE_KEY + CREDENTIAL_VERIFIER_KEY; the secret files at 0600) | all | 5 values → the R17-06 set |
| `podman build` + manual pod runs | the compose path / the k8s render path / the podman-compose path | compose/k8s | the manual pod path → compose/render (kept for the rootless precedent) |
| The k8s render | current — render_k8s_profile.py (render + preflight; never applies) | process-local-single-instance | current |
| Detailed Steps env setup | the compose `.env` / the k8s render values | compose/k8s | superseded by the compose env / render values |

## Task 2 — the updated procedure

The guide's procedure sections carry the current flow:

1. **Protected secret injection (R17-06)** — the generation commands (no
   values in the guide); the secret files at 0600; the credential registry
   (the verifier key >= 128 bits; the records with role/scopes/resources/
   expires_at within 90 days).
2. **Preflight (render)** — the render + preflight command (the profile, the
   session mode, the replicas/HPA, the rollout; the renderer never applies).
3. **Staging** — the isolated staging run (compose or k3d; the operator
   inputs: the four secrets, the bind attestation, the probe bind host; no
   live credentials).
4. **Migration** — the ordered apply (the migration job owns the schema; the
   server's schema gate refuses a below-version database).
5. **Readiness** — the /health/ready contract + the probe contract (the
   liveness exec + the readiness httpGet; the web bind reachable by the
   probe).
6. **Recovery** — the rehearsed path (migrations → readiness → drain →
   backup → wipe → restore → integrity → the operator-controlled recovery).

**The secret-value verification**: the examples carry generation commands
only — the long-literal scan over the guide finds no secret values (the
openssl rand references + the placeholder fixtures only).

## Task 3 — the isolated-staging execution (lab-host-4)

The documented sequence executed in the isolated staging environment — the
command-level results (the cross-referenced records):

| Step | Command-level result | Record |
|---|---|---|
| Render + preflight | `preflight PASS` (process-local, replicas=1, HPA=1); 0 unresolved placeholders | dep01 |
| Ordered migrations | 001-019 in **3s**; the ledger **19/19** | ops04 |
| Readiness | **READY t+1s** | ops04 |
| Drain | SIGTERM → `Shutdown signal received` → `Server stopped gracefully` | ops04 |
| Backup → wipe → restore | pg_dump (55674 bytes) → DROP FORCE → restore (**1s**) → integrity (**19/19 + 22 tables**) | ops04 |
| Recovery | the restart against the restored DB → **RECOVERED-READY t+1s** | ops04 |
| The k8s apply | the render → apply → **1/1 Running** + the endpoint 8080+8081 registered | dep01 |
| The registry revocation | the two-instance bound **<=12s** (the same tick) | ops03 |

**No private credentials or endpoints** in the records (the synthetic set;
the references are the archived packages' evidence files). The version
references: the image `sha256:4765d402…` (source `5c6c5d4`); the guide at
the closeout head.