# Tasks

- [x] [TPL-36] Define evidence fields that identify the selected assembly, MCP build digest, policy digest, runtime profile, and checks.      **DEFINED 2026-12-09**: the Manifest.BuildDigest (the assembly's MCP
      build identity) + the Observation.BuildDigest (the runtime-observed
      build) + the bundle's BuildDigest/BuildBinding/BuildBindingReason;
      the manifest/policy/profile/checks fields existing. [evidence/assembly-binding-2026-12-09.md](evidence/assembly-binding-2026-12-09.md)
- [x] [TPL-36] Bind the runtime-observed MCP build and policy digest to the selected assembly and reject mismatches or missing identities.      **BOUND 2026-12-09**: bindAssemblyToRuntime — matched/mismatch/missing;
      the binding rejects on mismatch or missing identity (the recorded axis). [evidence/assembly-binding-2026-12-09.md](evidence/assembly-binding-2026-12-09.md)
- [x] [TPL-36] Verify exact match and controlled mismatch outcomes using authorized fixtures and retain the results.      **VERIFIED 2026-12-09**: the six fixtures (exact match, controlled
      mismatch, the two missing identities, no-observer, the recorded axis) —
      all green; the controlplane suite green. [evidence/assembly-binding-2026-12-09.md](evidence/assembly-binding-2026-12-09.md)
- [x] [TPL-36] Confirm the evidence change preserves Spec 08's runtime contract and remains separate from external-consumer transport acceptance.      **CONFIRMED 2026-12-09**: additive fields (omitempty); the verdict
      derivation unaffected (the binding is its own axis); the control-plane
      evaluation is separate from external-consumer transport acceptance. [evidence/assembly-binding-2026-12-09.md](evidence/assembly-binding-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all four TPL-36 tasks are unchecked and no implementation or fixture evidence exists in the tree.

- Tasks 1–4: UNVERIFIED — no assembly identity fields, runtime binding check, or matching/mismatch fixture results found; nothing in the tree contradicts or confirms the design beyond `design.md`.
- Capability spec published (delta consumed): `openspec/specs/assembly-runtime-evidence/spec.md` (OPEN: NOT_RUN 2).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
