# Design — business readiness record

## Evidence classes

Every readiness claim names its source revision, product/configuration,
consumer surface, environment, evidence class, result, and accountable owner.
Keep these classes distinct:

1. **Specified:** a source or OpenSpec contract describes the behavior.
2. **Hermetically exercised:** a test or fixture proves bounded behavior at a
   named revision and fixture identity.
3. **Operationally observed:** a named host/consumer run exercises the exact
   deployment path.
4. **Accepted:** an accountable business/security/data/platform/service owner
   accepts the bounded use and its remaining risk.

A result in one class cannot be represented as a later class. Generated
catalog counts are lifecycle data, not assurance percentages.

## Claim and handoff rule

The readiness record groups required controls by a selected business use and
deployment profile. Every open external decision has an accountable role,
missing input, dependency, and next evidence receipt. If the owner, profile,
test, current revision, or receipt is missing, retain `NOT_RUN` or `UNPROVEN`
and do not report the selected use as accepted. A broad label such as
“enterprise ready” cannot replace the control-by-control record.

## Acceptance evidence

This package proposes a documentation contract, not a new runtime verifier.
Its positive and negative cases can be rehearsed with a structured readiness
record and checklist: complete accepted evidence permits only a scoped
acceptance statement; missing owner, stale receipt, absent required control,
or an advisory-only client route keeps the statement blocked. The separate
reviewer records each case, source SHA, linked artifact, and verdict in the
package evidence before closure.

## Dependencies

Reuse the existing deployment, runtime evidence, operations, release, client,
and CI qualification specifications. This assessment does not copy their
protocols or replace their package tasks. The CI/MCP-client qualification is
the producer repository's evidence dependency; the separate
`guardrails-ci-qualification` owner supplies witness-specific evidence and
acceptance only within that package's scope.
