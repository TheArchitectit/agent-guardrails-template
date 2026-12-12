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

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `KUBERNETES-PROFILE-EVIDENCE-01` (A supported Kubernetes rollout) | **EXERCISED** | `scripts/render_k8s_profile.py` | `tests/test_render_k8s_profile.py` |
