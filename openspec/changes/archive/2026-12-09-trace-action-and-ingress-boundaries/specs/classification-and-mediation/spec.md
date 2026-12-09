# Classification and Mediation

> **Delta status (2026-12-04): PUBLICATION DEFERRED — not consumed.** This delta
> modifies requirements in the existing canonical spec
> [`openspec/specs/classification-and-mediation/spec.md`](../../../../../specs/classification-and-mediation/spec.md).
> The canonical requirement text it modifies is closure-evidenced (EXERCISED rows), so
> applying this draft now would replace verified text with unverified text and invalidate
> the closure table.
> The delta stays the authoritative draft; publication belongs to the archive ceremony
> after the originating change is accepted.

## MODIFIED Requirements

### Requirement: fail-closed destructive boundaries

At each destructive or irreversible boundary claimed as guarded, suspected injection SHALL block and escalate by default before the effect occurs. Policy MAY relax a specific boundary only through the bundle with an expiring waiver. Conformance evidence SHALL identify the consumer call site and demonstrate that a denied decision prevents the effect. A caller-invoked analysis tool alone SHALL NOT establish action-boundary mediation.

#### Scenario: ambiguous classification at delete

- **GIVEN** a delete action whose triggering context includes suspected injection
- **WHEN** default policy evaluates the action
- **THEN** the action SHALL be blocked before execution and an escalation emitted

#### Scenario: analysis tool without action integration

- **GIVEN** an explicit scan tool that returns a suspected-injection verdict but has no connected action consumer
- **WHEN** conformance scope is reported
- **THEN** the claim SHALL be limited to the analysis tool and SHALL NOT state that the destructive action is intercepted
