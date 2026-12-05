# Tasks

- [ ] [TPL-37] Specify ordinary template CI's current root `.devgate` gitlink as `8ccb4467c70614c37f4a533428d2aa1e09a80517`.
- [ ] [TPL-37] Treat import commit `abc8c730e066a3377d4cac83d6605d249c6bf5b2` and proposed engine pin `17b3369908a2e1f4b7356fde0486d179c81eedcd` as branch-only evidence; require that consumer build to propagate this one immutable pin consistently through assembly and bootstrap.
- [ ] [TPL-37] Validate affected scripts and tests, then verify a clean authorized recursive or standalone fetch resolves to the selected commit before changing ownership.
- [ ] [TPL-37] Record pin and fetch evidence without private repository topology; preserve DG-08 as the reusable-bootstrap item.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — all four TPL-37 tasks are unchecked, and the anchoring pin claim is unverifiable from this checkout.

- Tasks 1–4: UNVERIFIED — no pin-ownership record, script/test validation, or clean-fetch evidence is retained in the package.
- Pin claim `8ccb4467c70614c37f4a533428d2aa1e09a80517`: UNVERIFIED-OFFLINE — `/.devgate/` is a gitignored fixture (`.gitignore:78`), not a tracked gitlink at HEAD (`git ls-tree HEAD .devgate` empty). Per `docs/sprints/plans/active-release-and-toolchain.md`, absent authorized source access the fetch evidence is "record unavailable" — recorded here as such, not as a defect.
- Capability spec published (delta consumed): `openspec/specs/devgate-pin-ownership/spec.md` (OPEN: NOT_RUN 2).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
