# TPL-35 release publication and closure

## Why

The 2026-11-25 release rehearsal found that main did not match the then-current v3.8.11 annotated tag. That observation is historical. Release v3.8.15 has since been published from the reviewed main commit and its release checks and tag-bound acceptance evidence passed.

## What Changes

- Record the released version, exact commit and annotated tag object, public release URL, and successful release workflow jobs.
- Record the signed LAB-HOST-5 per-build acceptance receipt produced for the v3.8.15 tag.
- Preserve the earlier v3.8.11 mismatch as historical evidence rather than current release status.
- Close the release preparation and authorized publication follow-up based on the supplied release evidence.

## Capabilities

### New Capabilities

- `release-metadata-delivery`: Validate that release metadata and annotated tag identify the same reviewed commit.

### Modified Capabilities

None.

## Impact

This is a release evidence and traceability update. It does not change implementation or release workflows.
