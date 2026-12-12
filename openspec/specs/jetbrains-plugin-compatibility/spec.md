# jetbrains-plugin-compatibility Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

JetBrains plugin compatibility claims must be supported by the packaged artifact: declared IDE build bounds, compatible class files, and preservation of the canonical IDE-03 selection request (derived from `proposal.md`; the delta carried no Purpose).

## Requirements

### Requirement: JetBrains plugin compatibility claims are supported by its artifact
<!-- id: JETBRAINS-PLUGIN-COMPATIBILITY-01 -->

The JetBrains plugin SHALL declare only supported IDE builds. Its compiled artifact and bundled code SHALL be compatible with the runtimes and APIs of the declared builds. The verified artifact SHALL preserve the canonical IDE-03 selection request.

#### Scenario: Packaged metadata matches verified support

- **WHEN** the pinned build produces an installable plugin artifact
- **THEN** its descriptor bounds and Java/Kotlin class-file levels match the recorded supported IDE and runtime matrix.

#### Scenario: The supported builds pass compatibility verification

- **WHEN** the packaged artifact is checked against the supported IntelliJ builds
- **THEN** the compatibility checks accept the artifact and the evidence identifies the tested builds, wrapper, runtime and artifact.

#### Scenario: The verified artifact sends canonical selection

- **WHEN** an adopted local fixture uses the verified plugin artifact to validate synthetic source
- **THEN** the fixture receives the original selected text in the canonical request field.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `JETBRAINS-PLUGIN-COMPATIBILITY-01` (JetBrains plugin compatibility claims are supported by its artifact) | **WIRED** | `ide/jetbrains-plugin/build.gradle.kts` | the build pins Java 17 and the declared IntelliJ platform; no supported-build compatibility matrix runs on this host, so the compatibility claim is asserted not demonstrated (BEHAVIOR-PENDING, host-gated). Clears with: a host running `gradlew buildPlugin verifyPlugin` over the declared window (`pluginSinceBuild` 223 … `pluginUntilBuild` 241.*) with the plugin-verifier IDE downloads, recording the matrix (wrapper, runtime, artifact digest). Owner: IDE release maintainers (`IDE-05`). |
