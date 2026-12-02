# Tasks

## 1. Prepare and validate release metadata

- [x] 1.1 Prepare release metadata for v3.8.15 and verify the annotated tag identifies the reviewed commit.
- [x] 1.2 Add and run isolated release-gate tests in a temporary Git repository: matching annotated version tag at HEAD plus changelog entry passes; missing tag, lightweight tag, stale tag at parent, or missing changelog entry fails. Assert the test does not mutate real refs or contact a remote. (Historical local rehearsal: 7 passed.)

## 2. Verify the release contract and publication

- [x] 2.1 Run the release coverage test command and strict OpenSpec validation; the prior local rehearsal recorded 7 passing tests and valid strict validation.
- [x] 2.2 Verify the matching fixture passes and stale-tag fixture fails, with no publication step invoked by the fixture tests.
- [x] 2.3 Verify v3.8.15 publication and successful Release Coverage, Release Published, and Guardrails per-build acceptance jobs for the exact reviewed commit. See `evidence.md`.
- [x] 2.4 Record the signed LAB-HOST-5 acceptance receipt tied to `refs/tags/v3.8.15`.

## Workflow follow-up

- [x] The authorized release owner published the approved tagged release; public release and workflow evidence are recorded in `evidence.md`.
