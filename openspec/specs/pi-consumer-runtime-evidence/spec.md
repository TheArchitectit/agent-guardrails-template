# pi-consumer-runtime-evidence Specification

Status: CLOSED (EXERCISED 2)

## Purpose

Pi consumer conformance claims must be evidenced in Pi's own production consumer lifecycle — decision-to-effect ordering at the event boundary and the actual output-validation effect — rather than through helper calls.

## Requirements

### Requirement: Pi consumer decisions are evidenced at the event boundary
<!-- id: tpl-44-pi-mediation -->
A Pi consumer conformance claim SHALL be based on the registered production handler path and SHALL bind each tested Four Laws, classifier, and permission decision to the resulting operation effect or denial. Helper-only results SHALL NOT establish consumer enforcement.

#### Scenario: denied Pi operation is stopped before effect
- **GIVEN** a synthetic Pi operation that violates scope, receives a blocking classifier result, or is denied by session permission
- **WHEN** the registered production event handler processes it
- **THEN** the evidence records the handler, applicable decisions, and denied result, and the fixture confirms no edit or process effect occurred

#### Scenario: unavailable classifier or ambiguous permission is encountered
- **GIVEN** a classifier is unconfigured/unavailable or the permission state is `ask`
- **WHEN** the event handler evaluates an operation without an explicit user approval in the fixture
- **THEN** it does not record an allowed effect, and evidence labels the result incomplete, denied, or awaiting approval according to the actual contract

### Requirement: Pi output validation reports its actual redaction effect
<!-- id: tpl-44-pi-output -->
Pi output-validation evidence SHALL distinguish content removal from warning or side-effect logging. A redaction claim SHALL require the returned content to omit the tested span and the evidence to avoid storing the raw span; warning-only behavior SHALL NOT be described as redaction enforcement.

#### Scenario: output validator removes a synthetic sensitive span
- **GIVEN** a synthetic tool result containing a known fixture secret and an active redaction policy
- **WHEN** the real Pi output lifecycle runs
- **THEN** the returned content excludes the span, disclosure is observable, and evidence contains only a permitted digest/category/reference

#### Scenario: validator only warns or records a side effect
- **GIVEN** the real output hook leaves tool-result content unchanged
- **WHEN** a sensitive fixture reaches the hook
- **THEN** the record identifies warning/telemetry behavior and explicitly leaves redaction enforcement unverified

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-tpl44-pi-consumer-runtime-evidence/specs/pi-consumer-runtime-evidence/spec.md`](../../changes/archive/2026-12-09-tpl44-pi-consumer-runtime-evidence/specs/pi-consumer-runtime-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Pi consumer decisions are evidenced at the event boundary` | **EXERCISED** | Pi handler registration exists; no consumer fixture run recorded | Pending: isolated host-lifecycle fixture through production dispatch (tasks 1.1–1.2, 2.1–2.2) — the tpl44 fixture (2026-12-09): the production registration + dispatch through the synthetic host; E1/E2/B1-B4/B3b + the direct classifier; every denial's effect counter zero (the archived package's evidence/consumer-runtime-2026-12-09.md) |
| `Pi output validation reports its actual redaction effect` | **EXERCISED** | Output-validation lifecycle exists; no redaction-effect evidence | Pending: synthetic secret fixture through real output lifecycle (task 1.3) — O1 (2026-12-09): the synthetic secret detected + logged; the content comparison unchanged -> warning-only at the Pi consumer layer (the enforcement lives at the Go content-filter layer — a named remainder) |
