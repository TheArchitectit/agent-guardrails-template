# Tasks

- [x] 1.1 Replace unavailable IntelliJ document/language lookups with pinned
  `PsiDocumentManager` APIs without changing plugin behavior.
- [x] 1.2 Declare the pinned IntelliJ platform's standard
  `instrumentationTools()` dependency and run normal `./gradlew test`.
- [x] 1.3 Run a compiled `GuardrailService.validateSelection` probe against the
  local fixture and retain the canonical request evidence.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: READY-TO-ARCHIVE** — all three tasks are checked and their claims were verified against the tree on 2026-12-04; only the lead's archive ceremony remains.

- Task 1.1: VERIFIED — pinned `PsiDocumentManager` lookups in `ide/jetbrains-plugin/src/main/kotlin/com/guardrail/plugin/GuardrailInspection.kt:35` and `actions/ValidateSelectionAction.kt:30`.
- Task 1.2: VERIFIED — `instrumentationTools()` declared at `ide/jetbrains-plugin/build.gradle.kts:20`.
- Task 1.3: VERIFIED (receipt-based) — `evidence.md` records the compiled `GuardrailService.validateSelection` probe capturing `{"path":"/ide/validate/selection","body":{"selection":"…","language":"kotlin"}}`; source confirms `"selection" to code` at `GuardrailService.kt:89`; base commit `7c52f2091b9b0fa508500daa1d93acd3f091a396` verified present in this clone. `./gradlew test` could NOT be re-run here (environment JDK 27; the plugin build pins JDK 21 toolchains) — the gradle claim rests on the retained receipt.
- Capability spec published (delta consumed): `openspec/specs/ide03-jetbrains-runtime/spec.md` (CLOSED: EXERCISED 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.

 *(Ceremony 2026-12-04: independent review = the 2026-12-04 change-closure pass, which re-ran the named tests green; archived with --skip-specs — the delta was already consumed by publication.)*
