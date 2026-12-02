# TPL-35 release evidence

## Historical rehearsal (2026-11-25)

The initial release rehearsal observed that main was not release `v3.8.11` at `c7c4044`, where `VERSION` and its annotated tag pointed. This was the state at that time, not the current release status. The isolated release-coverage harness recorded 7 passing tests, including the matching annotated-tag fixture and expected failures for missing tag, lightweight tag, stale tag, missing changelog heading, and mixed generated/product changes with a stale tag. It made no changes to real refs and did not publish. Strict validation of the active change was recorded as valid at that time.

## Published release (2026-12-02 UTC)

- Version: `v3.8.15`
- Reviewed commit: `2cdc679933d7607ff9f89be1cbf89534824c5cf7`
- Annotated tag object: `fc0ede349cabc102adc50a262ba639e80f9c44de` (verified as an annotated tag peeling to the reviewed commit)
- Published: **2026-12-01 9:36:41 PM CST** (2026-12-02 03:36:41 UTC)
- Public release: [v3.8.15](https://github.com/TheArchitectit/agent-guardrails-template/releases/tag/v3.8.15)
- Release notes match the changelog: yes

The public run pages below link directly to each completed job, where GitHub exposes its job logs. All runs and jobs completed successfully on the exact reviewed commit. Runner and machine names are recorded from the verified evidence bundle.

| Workflow / job | Run | Direct job/log page | Runner | Machine | Result |
|---|---:|---|---|---|---|
| Release Coverage — Verify approved AIGGP | [46751424363](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46751424363) | [143195498642](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46751424363/job/143195498642) | `ci-host-a-guardrails-spare2` | `devgate-runner-ci-host-a-guardrails-spare2` | success |
| Release Coverage — Main is a tagged, documented release | [46751424363](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46751424363) | [143195498881](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46751424363/job/143195498881) | `ci-host-a-guardrails-spare1` | `devgate-runner-ci-host-a-guardrails-spare1` | success |
| Release Published — Verify approved AIGGP | [46803457604](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457604) | [143195454549](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457604/job/143195454549) | `ci-host-a-guardrails` | `ci-host-a-guardrails` | success |
| Release Published — Publish the tagged release | [46803457604](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457604) | [143195550123](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457604/job/143195550123) | `ci-host-a-guardrails-spare1` | `devgate-runner-ci-host-a-guardrails-spare1` | success |
| Guardrails per-build acceptance — isolated-build / Build and verify exact commit in isolated worker | [46803457635](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457635) | [143195454853](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457635/job/143195454853) | `ci-host-a-guardrails` | `ci-host-a-guardrails` | success |

## Signed LAB-HOST-5 acceptance receipt

The successful per-build acceptance run `46803457635`, attempt 1, produced a signed `guardrails-build-receipt/v1` for `refs/tags/v3.8.15`. [The signed receipt artifact](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457635/artifacts/15566838142) is artifact `15566838142` from the [direct acceptance job/log page](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46803457635/job/143195454853). The receipt binds candidate SHA `2cdc679933d7607ff9f89be1cbf89534824c5cf7` and check run `143195454853` to worker host `lab-host-5`, profile `qemu-kvm-offline`, and result `passed`. The execution runner was `ci-host-a-guardrails` on machine `ci-host-a-guardrails`.

The receipt records image digest `sha256:897b48fe24d1b86d6b67164c31b6f6427854af976f2bb5f3ce51a9580287ab0a`, a successful protocol initialize, 50 listed tools, and 9 benign results from `guardrail_advisor_list`. It records cleanup of the created resource. This was deterministic, model-free acceptance: the signed receipt reports `codex: not-run`. It was signed at **2026-12-01 9:37:51 PM CST** (2026-12-02 03:37:51 UTC) and verified against the checked public key (DER SHA-256 `d9eead7e57a06b046c9cb872e185bd4d28b8aa19113c1800419c768bed6bc0eb`). Receipt SHA-256: `4aa8bcdcfb120267e4bc89ac888bb387854b1d4c3e395c33535f45bb4d6ef5b3`.

The supplied machine-readable release checks and verified receipt were reviewed from the release evidence bundle. No private key, credential, or internal service URL is included here.
