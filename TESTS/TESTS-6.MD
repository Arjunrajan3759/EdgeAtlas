# P6 acceptance · Catalogue, evidence and administration

[Implementation brief](../PHASES/PHASES-6.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P6.md` and keep this file as the acceptance contract.

## Setup

Reviewed release, two simultaneous admin sessions, a non-admin, a CSV with duplicates and invalid entries, and controlled timestamps.

**Scope.** M02, M07, D1–D10, N3, N5. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P6-T01 · Catalogue threshold

**Procedure.** Count unique published variants and manufacturers excluding archived, synthetic, duplicated seller listings and mode records. Audit every mandatory field.

**Pass condition.** ≥30 verified variants and ≥5 manufacturers. Every published claim resolves to dated evidence. Separately identify class coverage and missing optional data.

### P6-T02 · Review workflow

**Procedure.** Create incomplete draft, submit for review, resolve missing host requirement, review and publish. Archive it and retrieve a saved historical revision.

**Pass condition.** Incomplete record stays private. One complete revision is visible at a time. Archived item leaves default discovery while previous evidence remains.

### P6-T03 · Conflicts

**Procedure.** Publish from two tabs using the same edit version. Assign competing source values for one performance claim.

**Pass condition.** Second stale edit is rejected. Both sources remain available to the reviewer. A disputed metric cannot prove a match.

### P6-T04 · Import safety

**Procedure.** Preview mixed valid and invalid rows, duplicate part identities, unsupported units, >500 rows and >2 MiB. Re-submit a confirmed valid batch.

**Pass condition.** Clear row reasons, zero partial publication or duplicate variants. Over-limit input is refused. Dated offer additions do not multiply products.

### P6-T05 · Freshness

**Procedure.** Use observations exactly 30 days old, one second older, one in the future, USD only and an out-of-stock offer.

**Pass condition.** Exact boundary remains fresh. Older offer flagged. Future date invalid. Wrong currency and unavailable offers cannot prove budget eligibility.

### P6-T06 · Administration

**Procedure.** Try publication as member and guest, disable a member and inspect the next private request. Review audit and public response.

**Pass condition.** Unauthorized writes denied, disabled member loses access, actor/time/change/reason recorded and unpublished values absent.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Catalogue count by maker and class, evidence coverage, sample revision diff, conflict and import reports with URLs and observation dates.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P7.
