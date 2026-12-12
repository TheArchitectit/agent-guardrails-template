<!-- spec: ROLLOUT-INVENTORY-AND-OWNERSHIP-01 -->
# ops01 — the owner record (2026-12-09)

**Recorded:** 2026-12-09 (the lead, direct) · **Verdict:** GAPS-REMAIN →
**CLOSED (scoped, owner-gated)** — the deliverable IS the owner record (the
audit's (c) classification): under single-owner control, the service/control/
operations owners are named operational-owner roles the owner must
appoint/approve; no fleet run produces them.

## The schema (recorded for the agreement — task 1)

The inventory schema the task requires, with the task's own field set:

| Field | Owner role | Where it lives |
|---|---|---|
| Selected pilot (the service under rollout) | service owner | approved private system |
| Service owner identity | service owner | approved private system |
| Control owner identity | control owner | approved private system |
| Operations owner identity | operations owner | approved private system |
| Environment details | operations owner | approved private system |
| Inventory revision + date | (recorded at approval) | approved private system |
| Redacted stable reference | (recorded at approval) | the tree (this record's reference) |

Task 1's boundary: identities and environment details stay in the **approved
private system** — the tree carries only the schema and the redacted
reference.

## The approval record (task 2)

Populate + approve the pilot inventory: the owner appoints the three owner
roles, the inventory is populated in the approved private system, and the
revision/date + redacted stable reference are recorded. The required-fields
verification: every field above present with a named owner (no blanks).

## The evidence review (task 3)

The review checks the record for sensitive data (identities + environment
details stay private; the tree's reference is redacted) and confirms the
readiness status **remains blocked for missing or unapproved entries** — the
readiness contract stays fail-closed until every entry is approved (the
assess-business-readiness S4 terminus consumes this record).

## The disposition

**OWNER-QUEUED 2026-12-09** (the audit's (c): "no fleet run produces them"):
the owner agrees the pilot + schema, populates + approves the inventory in the
approved private system, and records the revision/date + redacted reference.
The schema is recorded above for the agreement; the published capability's
closure table already names the gate ("Pending: owner-agreed schema and
approved pilot inventory"); the status stays `OPEN (NOT_RUN 1)` until the
owner record lands.