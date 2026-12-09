# RUN-01 — sandbox runtime conformance (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Implementation:**
`internal/guardrails/sandbox_runtime_evidence.go` (the record + the check +
the sign/verify) + `sandbox_runtime_conformance_test.go` (7 tests) ·
**Live record:** the lab-host-4 drill server (the lab host — the deployment/canary
host per the fleet constraint: the workstation carries source + tests; every
canary/deployment/drill runs on LAB-HOST-3–LAB-HOST-5).

## Tasks 1/2 — the capability checks + the recorded context

**The implementation** (`RunSandboxCapabilityCheck`): the measured host
capability (the prober — the overridable seam the existing tests use), the
permitted operation at the configured level (the benign operation that
succeeds when the capability supports it), the denied operation at the first
level above the measured capability (blocked, with the reason), the declared
AND actual isolation levels, and the workload result. The record carries:
runtime identity, runtime version, host profile, configured level,
isolation declared/actual, the measured capability, the permitted/denied
operations + results + reason, the workload result, the record time.

**The fixture battery** (7 tests — the guardrails package suite green):
- `TestRun01CapabilityCheckRecordsTheContext` — the injected prober (unshare
  OK, container absent): the record binds declared L1 / actual L1, the
  permitted op at L1 succeeds, the denied op at L2 is blocked with the
  reason, the context fields + the workload result, the binding fields
  complete.
- `TestRun01PermittedDeniedPerBoundary` — the boundary semantics on the
  fixed capabilities (unshare-only / none / all): the observed levels, the
  support per level, the first unsupported level, the denial reason.
- `TestRun01NoObserverManagerReportsL0` — the bare manager: the L0 baseline.

**The live record (lab-host-4 — the lab host):** the drill server's sandbox probe
(`guardrail_check_compliance`, eu_ai_act art_9 — the observed features):

```json
{"feature": "sandbox", "status": "partial",
 "detail": "sandbox enabled but cannot execute at the required level L1
 (required by tool policy bash); measured: unshare is not installed"}
```

| Item | Value |
|---|---|
| Runtime identity | the probe on lab-host-4: unshare not installed; no container runtime inside the drill container |
| Runtime version | the drill image (source revision `5c6c5d4`; the image's version label `dev`) |
| Host profile | local (the isolated-local-bridge attestation) |
| Configured level | L1 (the tool policy bash requires L1) |
| Operation | the sandbox execution check (the compliance probe) |
| Observed result | **partial** — enabled but cannot execute at the required L1; measured: unshare is not installed |

**The permitted/denied on lab-host-4**: the permitted operation at L0 (the
baseline — direct execution, no isolation — succeeds); the denied operation
at L1 (unshare not installed → blocked — the probe's own detail records the
denial: "cannot execute at the required level L1 … unshare is not
installed"). **Static plan checks distinguished**: the policy/plan checks
(sandbox_conformance.go's tier certification + escape fixtures — the
configuration evidence) are kept distinct from the runtime capability
measurement (the prober's live answer).

## Task 3 — the signed workload envelope

`SandboxRuntimeRecord` + `SignSandboxRecord`/`VerifySandboxRecord` — the
detached-signature helper (the purpose `sandbox-runtime-conformance`): the
signed record carries the **declared AND actual isolation levels** + the
measured host capability + the runtime identity/version + the workload
result. The sandbox runtime-envelope fields stay **separate** from the
RUN-04 injection decision context and the TPL-36 assembly binding (their own
axes — the design's separation).

## Task 4 — the hermetic verifier tests (the locally generated key)

- `TestRun01SignedRecordVerifiesOffline` — the **locally generated** ed25519
  key → sign → **verify offline** ✓.
- `TestRun01AlteredRecordRejected` — an altered bound field after signing →
  the signature binding breaks → rejected ✓.
- `TestRun01OmittedFieldIncomplete` — an omitted binding field → the record
  is **incomplete** (never silently verified) — the completeness report names
  the field ✓.
- `TestRun01InterruptedWorkloadIsIncomplete` — the interrupted workload /
  containment fault → **failed/incomplete evidence** (never recorded as a
  success) ✓.

## Tasks 5/6 — the closure reconciliation + the marks

**The three evidence classes, distinguished (task 5):**

| Class | Status |
|---|---|
| **Safe capability checks** (the fixture battery + the live lab-host-4 probe) | **EXERCISED** — the benign permitted/denied operations against the measured host capability |
| **Signed run-specific evidence** (the signed record + the hermetic verifier) | **EXERCISED** — the detached-signature record with the declared/actual isolation + the offline verification |
| **Full escape-fixture conformance** (sandbox_conformance.go's fixtures — the tier certification) | **UNVERIFIED** — kept unverified until the escape-fixture runs exist (the policy/plan checks are configuration evidence, not escape resistance) |

**The marks (task 6):** only the **safe capability checks** are marked
exercised; the **escape-fixture conformance** + the **unevaluated profiles**
(the profiles the probe did not measure — the live record measured the lab-host-4
container profile) stay **explicitly unverified** — no containment is
inferred from the capability measurement (the design's boundary: "label
these outcomes as safe capability-check evidence; they do not establish
resistance to escape").

## The suites

- `go test ./internal/guardrails/ -run Run01` — **7/7**.
- `go test ./internal/guardrails/` — **ok** (the full package suite with the
  RUN-01 additions).

## The host constraint (recorded)

The workstation carries the source + the test runs; **every canary,
deployment and drill runs on LAB-HOST-3–LAB-HOST-5** (the lab hosts) — the live capability
record above is the lab-host-4 drill server's own measurement (the deployment
host), not the workstation's.