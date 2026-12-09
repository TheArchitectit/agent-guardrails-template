# IDE-05 JetBrains plugin compatibility — the qualification (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (JDK 21 +
the wrapper build — the fleet constraint: the canary/deployment work runs on
LAB-HOST-3–LAB-HOST-5) · **Plugin:** `ide/jetbrains-plugin` (com.guardrail.plugin 1.0.0).

## Task 1.1 — the supported matrix (the documented scope + the source usage)

| Item | Value | Source |
|---|---|---|
| Product | IntelliJ IDEA **Community** (IC) | the intellijPlatform dependency `create("IC", "2023.3.2")` |
| Release range | **since-build 223 (IC 2022.3) – until 241.\* (IC 2024.1)** | plugin.xml `since-build="223"` + the gradle `sinceBuild.set("223")`/`untilBuild.set("241.*")` |
| Runtime | **JBR 17+** | the bytecode floor (below) |
| Verified build | **IC 2023.3.2 (build 233)** — inside the range | the 1.4 receipt (IC-233.13135.103, `IDE STARTED`) + the verification below |
| Source usage | Kotlin JVM 1.9.22; the intellij-platform gradle plugin 2.0.1; the platform dependency IC 2023.3.2; okhttp 4.12.0 + gson 2.10.1 | build.gradle.kts |

## Task 1.2 — the descriptor/bytecode alignment

- **The descriptor**: plugin.xml `since-build="223"` aligned with the gradle
  `sinceBuild 223` / `untilBuild 241.*` (the patchPluginXml task binds them).
- **The bytecode**: the triple target alignment — `options.release.set(17)`
  + `kotlinOptions.jvmTarget = "17"` + `-Xjdk-release=17` (the regression
  script's three greps).
- **The packaged artifact's class files**: the built ZIP's plugin JAR —
  **all 19 plugin classes at major version 61 (Java 17)** (javap-verified —
  the JBR 17 floor holds in the artifact; the pre-17-target receipt carried
  major 65, the current build carries 61).
- **The compatibility metadata**: the plugin.xml `since-build="223"` in the
  packaged JAR (META-INF/plugin.xml).

## Task 1.3 — the pinned wrapper + the JetBrains verification (lab-host-4, JDK 21)

- **The pinned wrapper**: gradle 8.6 (`gradle-8.6-bin.zip` — the wrapper
  distribution) under **JDK 21.0.13.1** (Temurin, lab-host-4).
- **`./gradlew buildPlugin`**: **BUILD SUCCESSFUL in 3m20s** →
  `guardrail-plugin-1.0.0.zip` (3,007,620 bytes; the guardrail-plugin/lib/
  JAR 46,156 bytes + the okhttp/okio/kotlin-stdlib deps).
- **`./gradlew verifyPluginStructure`**: **BUILD SUCCESSFUL** (the structure
  validation).
- **`./gradlew verifyPlugin`** (the IntelliJ Plugin Verifier CLI):
  **BUILD SUCCESSFUL** — "Verification reports for com.guardrail.plugin:1.0.0
  … Total time spent in plugin verification: 9 s 286 ms" — against the
  recommended IDE (the IC 233 platform — the supported build).
- **The regression script** (JDK 21): `test_jetbrains_bytecode_compatibility_
  regression_FAIL-3b71d9a2.sh` → **exit 0** (the audit's "regression script
  needs JDK 21 (closure env had 27)" — satisfied under the lab-host-4 JDK 21).

**The template findings (the verification drill's output):** the
`pluginVerifier()` dependency was missing from the dependencies block (the
verifyPlugin task had no verifier executable) + the
`intellijPlatform.pluginVerification.ides` block was unconfigured (no IDE
resolved for verification) — both added (pluginVerifier() + the
`pluginVerification { ides { recommended() } }` block); the findings are
recorded as the build-file gaps the verification exercise exposed.

## Task 1.4 — the pinned installed-plugin runtime observation (the prior receipt)

The 2026-11-27 receipt (evidence.md): the official `ideaIC-2023.3.2.tar.gz`
(SHA-256 d2521101…) + the trusted `jetbrains-java17-release-plugin.zip`
(SHA-256 f55b283c…) under Debian Bookworm + Xvfb — **the actual launcher
reached `IDE STARTED` for IC-233.13135.103 (2023.3.2)**; the packaged ZIP
installed into the temporary profile's custom plugins; JBR 17.0.9.

## Task 2.1 — the review

The matrix (1.1), the alignment (1.2), the wrapper + verification runs (1.3)
+ the runtime observation (1.4) — the review records the exact build/runtime
evidence (IC 2023.3.2 / build 233 / JBR 17.0.9 + JBR 17 bytecode floor); the
strict OpenSpec + the repository gates at the head; the standing second-party
qualifier (the nightly fleet drift-scan + internal-id scrub).

## The record

| Item | Value |
|---|---|
| Plugin | com.guardrail.plugin 1.0.0 |
| Matrix | IC 223–241.*; JBR 17+ |
| Artifact | guardrail-plugin-1.0.0.zip (3,007,620 bytes; 19 classes, major 61) |
| Descriptor | since-build 223 |
| Verification | verifyPluginStructure PASS; verifyPlugin PASS (9s286ms, IC 233); regression exit 0 |
| Runtime observation | IC-233.13135.103 IDE STARTED + the plugin installed (2026-11-27 receipt) |
| Build | gradle 8.6 wrapper; JDK 21.0.13.1 (lab-host-4); buildPlugin 3m20s |