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

Published 2026-12-04 from
[`changes/ide03-jetbrains-runtime-followup/specs/ide03-jetbrains-runtime/spec.md`](../../changes/archive/2026-12-04-ide03-jetbrains-runtime-followup/specs/ide03-jetbrains-runtime/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `JetBrains selection validation compiles and sends the canonical field` | **EXERCISED** | `ide/jetbrains-plugin/src/main/kotlin/com/guardrail/plugin/GuardrailService.kt` (`validateSelection`, `"selection" to code` at line 89), `PsiDocumentManager` lookups (`GuardrailInspection.kt:35`, `ValidateSelectionAction.kt:30`), `build.gradle.kts:20` `instrumentationTools()` | [Compiled probe receipt](../../changes/archive/2026-12-04-ide03-jetbrains-runtime-followup/evidence.md) (base `7c52f20` — commit verified in this clone) + source verified 2026-12-04. `./gradlew test` not re-run in this pass (JDK 21 unavailable; environment has JDK 27) |
