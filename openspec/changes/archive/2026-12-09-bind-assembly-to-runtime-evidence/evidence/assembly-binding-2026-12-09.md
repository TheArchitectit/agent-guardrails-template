# TPL-36 — assembly-to-runtime binding (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Implementation:**
`internal/controlplane/` (manifest.go + evaluate.go) · **Tests:** 6 new
(`tpl36_binding_test.go`) — the controlplane package fully green.

## Task 1 — the assembly identity fields

The evidence fields identifying the selected assembly:

| Field | Where |
|---|---|
| The selected assembly (manifest identity) | `ManifestDigest` (the bundle's existing field) + the manifest's `Version`/`Profile` |
| **MCP build digest** | `Manifest.BuildDigest` (new — the image digest or build-commit digest; omitempty) + the bundle's `BuildDigest` |
| Policy digest | `Manifest.PolicyDigest` → the bundle's `PolicyDigest` (existing) + the Observation's `PolicyDigest` |
| Runtime profile | the bundle's `Profile` (existing) |
| Checks | the bundle's `Checks` (existing) + `ComponentState` observations |
| **The binding outcome** | the bundle's `BuildBinding` (matched/mismatch/missing) + `BuildBindingReason` (new) |

The Observation carries the runtime-observed `BuildDigest` (new) — the
per-component build identity the observer reports.

## Task 2 — the binding + the rejection

`bindAssemblyToRuntime(assemblyBuild, observedBuilds)`:

- **"matched"** — every observed component reports the assembly's build digest.
- **"mismatch"** — any observed identity differs (the reason names both
  identities).
- **"missing"** — either side carries no build identity (the assembly
  declares none, or no component reported one, or no observer at all).

The binding **rejects on mismatch or missing identity** — the outcome is the
bundle's recorded axis (`BuildBinding` + `BuildBindingReason`); the
evaluation's other stages still run (the binding rejects the
assembly-to-runtime claim, not the evaluation).

## Task 3 — the fixtures (the results retained)

| Fixture | Outcome |
|---|---|
| `TestTpl36ExactMatchBinds` | assembly build = observed build → **matched**, no reason |
| `TestTpl36ControlledMismatchRejectsTheBinding` | observed build-y vs assembly build-x → **mismatch**, the reason names both |
| `TestTpl36MissingAssemblyIdentityRejectsTheBinding` | the assembly declares no build → **missing** (the reason names the assembly) |
| `TestTpl36MissingRuntimeIdentityRejectsTheBinding` | no component reports a build → **missing** (the reason names the component) |
| `TestTpl36NoObserverReportsMissing` | no observer at all → **missing** |
| `TestTpl36BindingIsTheRecordedAxis` | the binding rides the bundle (the evaluation identity present; the stages ran) |

All six green; the controlplane package suite green with them.

## Task 4 — the Spec 08 contract + the transport separation

- **Spec 08's runtime contract preserved**: the changes are additive
  (`BuildDigest`/`BuildBinding`/`BuildBindingReason` — omitempty on the
  manifest; the bundle carries the new fields); the verdict derivation
  (`deriveVerdict`) is unaffected — the binding is its own recorded axis
  (the bundle is produced; the binding rejects the assembly-to-runtime
  claim). Historical manifests/bundles decode unchanged (omitempty).
- **Separate from external-consumer transport acceptance**: the binding is
  the control-plane composition evaluation (Spec 08) — the selected
  assembly's build/policy identity against the runtime observations. An
  external consumer's transport acceptance (the client/transport qualification
  surface) is a separate claim — the binding does not imply it and is not
  implied by it.