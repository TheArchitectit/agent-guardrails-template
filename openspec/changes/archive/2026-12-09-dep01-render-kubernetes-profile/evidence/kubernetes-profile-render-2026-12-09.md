# dep01 — Kubernetes profile render + disposable-cluster run (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (the disposable
cluster host — the fleet constraint: the workstation carries source; the
canary/deployment/drills run on LAB-HOST-3–LAB-HOST-5) · **Renderer:**
`scripts/render_k8s_profile.py` (render + preflight — never contacts a
cluster, no apply by design).

## Task 1 — the deterministic render

The explicitly supported private profile: **`process-local-single-instance`**
(`mcp-server/deploy/profiles/process-local-single-instance.yaml` —
session_mode process-local, replicas 1, Recreate, HPA 1/1, routing
cluster-ip). The render (`--version v3.8.20 --git-commit <head>`):

- **`preflight PASS`** — (process-local, replicas=1, HPA=1…).
- **Unresolved placeholders: 0** (the `${...}` scan over the rendered output).

## Task 2 — the unit validation

The preflight validates the rendered objects as a unit (profile, listener,
Service, ingress, auth references, probes): **9 tests + 10 subtests**
(`tests/test_render_k8s_profile.py` — the qualified objects, replica/HPA
bounds, field types, overlapping rollout, the session-mode consistency, the
serialized wire-YAML validation, the unsupported-profile masking). Invalid
or inconsistent output is rejected **before apply** (the renderer never
applies; the preflight is the gate).

## Task 3 — the disposable-cluster run (lab-host-4, k3d)

**The cluster:** k3d v5.8.1 (k3s v1.31.4) — `k3d cluster create r01-drill`
(**24s**); the image `guardrail-mcp:v3.8.20` (the tpl53-drill image,
`sha256:4765d402…`, source `5c6c5d4`).

**The apply + the gauntlet (recorded honestly — every finding):**

| Step | Outcome |
|---|---|
| Apply (namespace `guardrail` created) | **all five objects created** — Deployment, Service, NetworkPolicy, HPA, PodDisruptionBudget (`guardrail-mcp-server`) |
| ImagePullBackOff | the k3d import claimed success but did not land — the direct `ctr -n k8s.io images import` did (the image `sha256:4765d402…` in the node's containerd) |
| ImagePullBackOff (again) | **`imagePullPolicy: Always`** (the template's registry-backed assumption) + the local image → patched IfNotPresent for the disposable cluster |
| CreateContainerConfigError | `secret "guardrail-db-credentials" not found` — the **four operator secrets** created (db-credentials, redis-credentials, api-keys, jwt-secret — synthetic values) |
| CrashLoop (config) | **`WEBHOOK_ENCRYPTION_KEY` required** (the local profile, R17-06) — the template's env lacks the R17-06 trio → patched (WEBHOOK_ENCRYPTION_KEY, TEAM_ENCRYPTION_KEY, FALLBACK_API_KEY) |
| CrashLoop (config) | **CORS wildcard + PRODUCTION_MODE=true** → `CORS_ALLOWED_ORIGINS` explicit (patched) |
| Database ping refused | **DB_SSLMODE=require** (template literal) vs the plaintext store → patched disable |
| Database ping refused (pod path) | **the NetworkPolicy egress assumes in-cluster stores** (`app: postgres`/`app: redis` podSelectors) — the host-published stores are outside the egress → **the in-cluster postgres + redis deployments** created (the template's own topology; the secrets repointed at the in-cluster services; migrations run in-cluster — ledger 19/19) |
| Redis timeout | **`REDIS_USE_TLS=true`** (template literal) vs the plaintext redis → patched false |
| 0/1 (readiness) | **WEB_BIND_HOST loopback** vs the readiness probe (httpGet podIP:8081) → WEB_BIND_HOST=0.0.0.0 |
| Wildcard-bind rejection | the local profile rejects the web wildcard bind → **`DEPLOYMENT_BIND_ATTESTATION=isolated-local-bridge`** (the attestation the drills carry) |
| **Final state** | **`1/1 Running` — 0 restarts; the endpoint `10.42.0.26:8080, 10.42.0.26:8081` registered** — the readiness probe passes; the server READY |

**The template findings (the drill's real output):** the rendered template
lacks (1) the R17-06 secret trio, (2) the bind attestation env, (3) the
WEB_BIND_HOST for the probe contract, (4) the REDIS_USE_TLS/DB_SSLMODE
defaults assume TLS-capable stores, (5) the `Always` pull policy assumes a
registry. Each is an operator input on the disposable cluster (patched +
recorded) — the findings belong to the template's follow-up (the render +
preflight themselves PASS — the findings are the apply-time inputs).

## The record

| Item | Value |
|---|---|
| Image | `guardrail-mcp:v3.8.20` — `sha256:4765d402cf3fa69c…` (source `5c6c5d4`) |
| Config | the local profile + the isolated-local-bridge attestation; the four operator secrets (synthetic); the operator env patches (recorded above) |
| Cluster | k3d r01-drill (k3s v1.31.4; created 24s; deleted at teardown) |
| Outcome | **deployment 1/1 Running; endpoint 8080+8081 registered; readiness PASS** |
| Redaction | the synthetic values (no live credentials; the drill's tokens/keys are the scratch set) |

## The teardown

`k3d cluster delete r01-drill`; tpl53-pg + tpl53-redis + tpl53-drill-net
removed; the image tag + the k3d binary + the drill files removed; zero
remaining.