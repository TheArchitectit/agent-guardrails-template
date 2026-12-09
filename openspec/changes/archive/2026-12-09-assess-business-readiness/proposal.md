# Assess Agent Guardrails business readiness

## Why

The enterprise namespace describes a desired multi-year program, while the
current product tree contains a running MCP/REST service, advisory client
material, incomplete runtime paths, environment-specific CI, and open
deployment/operations requirements. Business adoption needs one current,
revision-bound view of what is shipped, qualified, and still owner-dependent.

## What Changes

- Publish a business-readiness gap analysis pinned to the current source,
  generated OpenSpec catalog, and current native CI evidence.
- Distinguish source behavior, hermetic qualification, live operational
  observation, and accountable business acceptance.
- Route open work to existing capability and sprint plans; keep the CI
  environment/MCP-client package as a dependency, not a duplicate witness.
- Add requirements for bounded claims, owner handoffs, and readiness blocking
  when required evidence is missing, stale, or unaccepted.

## Impact

Planning and documentation. This change does not implement runtime controls,
change the release process, certify a framework, or assert that any external
organization has accepted the product. The adopter's actual product,
security, privacy, data, platform, legal, release, and service owners retain
their own decisions. The companion sprint plan defines the evidence and
independent review needed before these proposed requirements may be accepted.
