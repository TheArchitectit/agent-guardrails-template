# kubernetes-profile-evidence Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines reviewable evidence for rendering and verifying a supported Kubernetes profile as part of an enterprise deployment rollout.

## Requirements

### Requirement: A supported Kubernetes rollout
<!-- id: KUBERNETES-PROFILE-EVIDENCE-01 -->
A supported Kubernetes rollout SHALL produce a version-bound manifest whose application bind, Pod reachability, private ingress, authentication, and probes agree with the selected supported profile.

#### Scenario: the rendered Service or health probes target Pod networking but the selected profile does not permit the application listener to be reached there
- **WHEN** the rendered Service or health probes target Pod networking but the selected profile does not permit the application listener to be reached there
- **THEN** preflight rejects the render and records the failed check without applying it.

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-dep01-render-kubernetes-profile/specs/kubernetes-profile-evidence/spec.md`](../../changes/archive/2026-12-09-dep01-render-kubernetes-profile/specs/kubernetes-profile-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `A supported Kubernetes rollout` | **EXERCISED** | `scripts/render_k8s_profile.py` (render + preflight) exists | `tests/test_render_k8s_profile.py` (9 tests) passes in `python3 -m pytest tests/ -q` (79 passed 2026-12-04) but covers profile/render validation only. Tasks 1–3 (evidence run, disposable-cluster apply, documented commands) unchecked — the lab-host-4 k3d run (2026-12-09): render + preflight PASS (0 placeholders); the 9-test unit validation; the apply gauntlet (the image import, the pull policy, the four operator secrets, the R17-06 trio, the CORS/SSLMODE/TLS/bind findings, the in-cluster datastores, the attestation) -> 1/1 Running, endpoint 8080+8081 (the archived package's evidence) |
