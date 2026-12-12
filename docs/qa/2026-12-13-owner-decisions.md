# Open owner decisions (2026-12-13)

> Four decisions this run did **not** make, because they are not an agent's to
> make. Each is recorded here with the owner the repository's own audit register
> assigns (`openspec/audits/2026-11-25-template-gap-register.md`) and the exact
> condition that closes it. An agent that "fixes" any of these by editing a
> record would be fabricating the fact the record exists to hold.

## 1. The version-truth release history — release process

`check_version_truth.py` reports seven tags with no CHANGELOG section
(`v0.2.0`, `v1.11.0`, `v2.1.0`, `v2.3.0`, `v2.4.0`, `v2.5.0`, `v3.8.9`). The
four sections that claimed tags which never existed (`1.0.0`/`1.1.0`/`1.3.0`/
`1.4.0` against the real `v1.0`/`v1.1`/`v1.3`/`v1.4` tags) were corrected on
2026-12-12.

**Decision needed:** backfill release notes for those seven releases, or record
a decision to stop at the oldest documented release and accept the rest as
pre-agreement history.

**Why no agent wrote it:** a CHANGELOG section for a release nobody documented
is an invented record. The gate is accepted debt in
`.guardrails/openspec-gate-debt.json` (`accepted.version-truth`, owner
`release-process`) and stays red until the owner decides.

## 2. Windows pilot host provisioning — Deployment/pilot QA maintainers (`TPL-43`)

Eight requirements in `local-docker-compose-pilot` need an authorized Windows
host/VM (Docker Desktop + WSL 2 engine + PowerShell) that the live fleet map
does not contain: `LOCAL-DOCKER-COMPOSE-PILOT-02/03/07/09/10/12`,
`tpl-43-windows-cold-start`, `tpl-43-windows-engine-startup`.

**Decision needed:** provision and authorize that host (cold start, engine
unavailable, clean fixed-name project state), then run tpl43 tasks 1.1–2.3.

**Why no agent closed it:** the launcher is implemented and its acceptance
procedure is written. What is missing is the host it must run on. Every cell
now says so, and the acceptance-status paragraph records that provisioning is
an ownership action.

## 3. Permission authority for shared documents — Platform auth/operations (`OPS-03`)

`ORGANIZATION-SCOPED-DOCUMENT-ACCESS-01` is `NOT_RUN`: the document surfaces
are inventoried, but no approved permission source or access profile has been
selected, so cross-organization isolation cannot be demonstrated.

**Decision needed:** select the permission source and access profile, then run
tasks 1.1–1.3 (boundary enforcement and paired-identity tests).

Note: the register's `TPL-54` row carries no owner cell at all — three
architecture rows (`TPL-52`–`TPL-54`) lost their State and Owner columns when
the identifier reconciliation was pasted in. Assigning those roles is itself an
owner act; this run recorded the gap instead of inventing roles.

## 4. Rollout inventory approval — Platform operations (`OPS-01`)

`ROLLOUT-INVENTORY-AND-OWNERSHIP-01` is `NOT_RUN`: no approved inventory
(consumers, topology, supported profile, data/network boundaries, applicable
controls, accountable service/control/operations owners) exists.

**Decision needed:** approve the schema and the pilot inventory in the private
system the rollout owner controls; this repository carries redacted references
only.

## What this run did decide

- `OPENSPEC-CATALOG-IDENTITY-02` closed to `EXERCISED` because its artifact
  existed (`TPL-55`) and the invariant now has a control that fails when it
  breaks. That is an agent's decision: read the artifact, bind the control.
- The remaining thirteen host-gated and three absent requirements were **not**
  promoted. `WIRED` and `NOT_RUN` are the honest states, and the audit keeps
  reporting them.
