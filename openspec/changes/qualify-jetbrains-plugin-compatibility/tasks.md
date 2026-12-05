# Tasks

## 1. Implement and verify

- [ ] 1.1 Establish the supported IntelliJ product, release and runtime matrix from the documented plugin scope and actual source usage.
- [ ] 1.2 Align Java and Kotlin targets and the generated plugin descriptor with the supported matrix. Verify the packaged artifact's class files and compatibility metadata.
- [ ] 1.3 Run the pinned wrapper and JetBrains verification against the supported builds. Exercise the verified artifact in a local plugin-load or service fixture and confirm the canonical selection request.
- [x] 1.4 Run the pinned IntelliJ Community 2023.3.2 distribution with its bundled JBR 17.0.9 in an isolated Debian/Xvfb profile, install the packaged ZIP, and observe the actual IDE log report `Loaded custom plugins: Guardrail (1.0.0)`. See `evidence.md`; this is one-build runtime evidence, not full matrix closure.

## 2. Review and archive

- [ ] 2.1 Independently review all scenarios, record exact build and runtime evidence, run strict OpenSpec and repository gates, then archive the accepted change.

The [packaging evidence](evidence.md) verifies the installable ZIP for the pinned IntelliJ build. The CI-HOST-A run verified loading and the canonical selection request on IntelliJ Community 2023.3.2. The declared IDE range and broader product matrix remain open.

The runtime evidence uses only explicit, hash-pinned JetBrains and plugin artifacts in a disposable container/profile. It does not scan or execute arbitrary host runtimes, alter host IDE profiles, or claim UI/service acceptance beyond the observed plugin load.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — matrix tasks 1.1–1.3 are unchecked; 1.4 is one-build runtime evidence only, as the task text itself bounds it.

- Task 1.4: VERIFIED (receipt-based) — `evidence.md` records the IntelliJ Community 2023.3.2 (JBR 17.0.9) install/load run reporting `Loaded custom plugins: Guardrail (1.0.0)`; hash-pinned artifacts and disposable-container procedure documented.
- Tasks 1.1–1.3: UNVERIFIED — supported product/release/runtime matrix, descriptor alignment, and verification runs are not recorded. Static assertions of `tests/regression/test_jetbrains_bytecode_compatibility_regression_FAIL-3b71d9a2.sh` verified in source (`options.release.set(17)`, `kotlinOptions.jvmTarget = "17"`, `-Xjdk-release=17`, Gradle 8.6 wrapper); the script itself NOT_RUN here (requires JDK 21; environment has 27).
- Capability spec published (delta consumed): `openspec/specs/jetbrains-plugin-compatibility/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
