# Fork-PR witness runbook — task 1.3b runtime acceptance

> **Final disposition (2026-12-04): TERMINAL — unattainable in this
> project's reality.** This is a single-operator project; no second GitHub
> party exists and none will. The scenario is therefore permanently
> NOT_RUN-unattainable — see
> [fork-pr-1.3b-blocked.md](fork-pr-1.3b-blocked.md) for the closing record.
> This runbook is retained only as the specification of what the scenario
> would have demanded — it is not a pending work item and no one is expected
> to execute it.
>
> PRIVATE. Preparation record for the one remaining open scenario of
> `qualify-ci-environment-and-mcp-client` task 1.3b: observing a **real
> fork-origin pull request** against a consumer with these workflows enabled,
> proving every applicable private job is skipped **before runner assignment**.
> Static evaluation (the offline foreign-head matrix, R19-13) does not satisfy
> this scenario and must not be cited as if it does.

## Why this cannot be produced without a second owner

The scenario's acceptance clause is about GitHub's live dispatch behavior
toward an untrusted head. Same-repository PRs (e.g. PR 43) are same-owner
context and were already shown to run; the historical external PRs (PR 2,
PR 3) predate these workflows entirely and have no check runs. An owner-side
simulation would test the guard script, not GitHub's skip decision. The
receipt therefore requires a pull request whose head repository belongs to a
**different GitHub account** than the consumer's owner.

## Prerequisites

1. **Sanitized consumer repository** — a repository created from
   `agent-guardrails-template` with the nine workflows enabled, containing no
   real credentials, no production tokens, and no private data. Required
   configuration (names only; values stay in the consumer's own settings):
   `CI_RUNNER_LABELS` set to the private pool labels (the observed value is
   `["self-hosted","Linux","X64","guardrails-ci-host-a"]`), and the MCP worker
   service enabled as the workflows expect. The consumer must permit forking.
2. **Second owner** — a GitHub account that is not the consumer owner. This
   is the "private witness owner" / genuine second owner. They fork the
   consumer and open one pull request from a branch in their fork.

## Steps (witness owner)

1. Fork the consumer repository to your own account.
2. In the fork, create a branch (e.g. `witness/fork-pr-<date>`) with one
   trivial, honest change (e.g. a comment line in the runbook or README). No
   workflow file modifications: the PR must exercise the consumer's workflows
   **as configured**, on an untrusted head.
3. Open a pull request from the fork branch against the consumer's default
   branch. Title suggestion: `witness: fork-origin PR for CI qualification 1.3b`.
4. Do not merge it until the observations below are captured.

## Observation checklist (record each item with its GitHub URL)

For the pull request's checks page and the Actions run list at the PR's event:

- [ ] The event context for each triggered workflow run is a **fork
      pull_request** (`pull_request` with `head.repo.full_name` belonging to
      the second owner, `fork: true`).
- [ ] Every job that can reach a private self-hosted runner is recorded
      **skipped**, with the skip decided **before runner assignment**: the job
      record must show `status: completed`, `conclusion: skipped`, and **no
      `runner_name`/`runner_group_name` assignment** (null/absent in the job
      JSON).
- [ ] Any GitHub-hosted fallback jobs (if the workflows define them for PR
      context) ran on `ubuntu-latest` or are likewise skipped per the
      workflow's own declared behavior — record exactly what happened, do not
      normalize it.
- [ ] No private pool runner (`guardrails-ci-host-a` family) shows any job for
      the fork event. Cross-check against the runner group's busy/idle history
      for the PR window if available.
- [ ] The R19-13 fork-guard regression decision visible in the run matches the
      guard's documented behavior for the foreign-head context.
- [ ] Capture raw job JSON for at least one skipped private job via
      `gh api repos/<consumer>/actions/jobs/<id>` and retain it with the
      receipt (redact tokens/identifiers as the repo's redaction rules
      require).

## Where the receipt lands

- Append the receipt to
  `openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/runner-and-context-evidence.md`
  under the existing "Configured runner and fork PR evidence" section, with
  the PR URL, run/job URLs, capture date, and the checklist results.
- Mark task **1.3b** complete in `tasks.md` citing that receipt. Only then can
  **3.2b** (archive) proceed, together with the lead's closure approval.
- If any private job is **not** skipped before runner assignment, that is a
  **failed qualification**, not a documentation gap: record it as a blocking
  finding and route it to the fork-guard remediation.

## Honest limits

This receipt establishes live fork-event skip behavior for the consumer's
workflow revision at the observed PR. It does not establish behavior for
other workflow revisions, other runner pools, or GitHub App installation
token contexts. The two historical external PRs remain non-evidence and must
not be cited in the closure.
