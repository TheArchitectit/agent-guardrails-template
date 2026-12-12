# ide03-jetbrains-runtime Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

The JetBrains plugin must compile against its pinned IntelliJ platform and send the selected source under the canonical request field to the IDE REST endpoint (derived from `proposal.md`; the delta carried no Purpose).

## Requirements

### Requirement: JetBrains selection validation compiles and sends the canonical field
<!-- id: IDE03-JETBRAINS-RUNTIME-01 -->

The JetBrains plugin SHALL compile against the pinned IntelliJ platform and its
selection-validation service SHALL send the selected source under the canonical
`selection` JSON field to `/ide/validate/selection`.

#### Scenario: compiled selection request reaches the fixture

- **GIVEN** the plugin is built with the pinned IntelliJ platform and standard
  instrumentation tools
- **WHEN** the compiled `GuardrailService` validates Kotlin source selection
- **THEN** the fixture receives HTTP POST JSON containing the exact source under
  `selection` and the language identifier under `language`

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `IDE03-JETBRAINS-RUNTIME-01` (JetBrains selection validation compiles and sends the canonical field) | **WIRED** | `ide/jetbrains-plugin/src/main/kotlin/com/guardrail/plugin/GuardrailService.kt` | the selection-validation service sends the canonical field; the compiled probe and IntelliJ load are NOT_RUN on this host (no IntelliJ platform build), so the compile-and-load half has no control (BEHAVIOR-PENDING, host-gated). Clears with: a host whose IntelliJ platform build runs (the plugin's gradle wrapper against the pinned IC 2023.3.2, downloaded through the intellijPlatform repositories) and executes the compiled selection probe against the fixture. Owner: IDE/server maintainers (`IDE-03`). |
