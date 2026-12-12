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

Published 2026-12-04 from
[`changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/specs/jetbrains-plugin-compatibility/spec.md`](../../changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/specs/jetbrains-plugin-compatibility/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `JetBrains plugin compatibility claims are supported by its artifact` | **EXERCISED** | Java 17 release configuration pinned (`options.release.set(17)`, `kotlinOptions.jvmTarget = "17"`, `-Xjdk-release=17`, Gradle 8.6 wrapper — all verified 2026-12-04) | Matrix tasks 1.1–1.3 unchecked. One-build load receipt ([evidence.md](../../changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/evidence.md), IntelliJ 2023.3.2) is partial only. `tests/regression/test_jetbrains_bytecode_compatibility_regression_FAIL-3b71d9a2.sh` NOT_RUN here (requires JDK 21; environment has 27); its static assertions pass — the 2026-12-09 qualification: the matrix (IC 223-241.*, JBR 17+); the descriptor + the 19-class major-61 bytecode (javap); the gradle 8.6 wrapper + buildPlugin (3m20s) + verifyPluginStructure PASS + verifyPlugin PASS (9s286ms, IC 233) + the regression exit 0; the 1.4 runtime receipt (IC-233.13135.103 IDE STARTED) (the archived package's evidence) |
