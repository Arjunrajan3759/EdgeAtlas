# P2 acceptance · PostgreSQL schema and data access

[Implementation brief](../PHASES/PHASES-2.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P2.md` and keep this file as the acceptance contract.

## Setup

Disposable database pair. Synthetic variants, fixed UTC clock, two accounts, two catalogue revisions, an empty database and a prior migration snapshot.

**Scope.** D1–D10, M02, M06, M07, N3, N6. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P2-T01 · Migration lifecycle

**Procedure.** Apply all migrations from empty twice. Upgrade a prior snapshot. Rebuild another database from scratch and compare schema definitions.

**Pass condition.** Second run has no pending work, schema matches, existing seed identities persist and recovery steps succeed in isolation.

### P2-T02 · Identity and constraints

**Procedure.** Insert two variants of a family, two sellers for one variant, duplicate vendor revision, orphan profile and negative capacity.

**Pass condition.** Two variants remain distinct, two offers do not duplicate a variant. Invalid or duplicate records are rejected atomically.

### P2-T03 · Typed facts

**Procedure.** Round-trip unknown, disputed, not applicable and zero. Compare 8 GB to 8 GiB and record an exact INR decimal.

**Pass condition.** 8,000,000,000 and 8,589,934,592 bytes remain distinct. All four evidence states and monetary values survive conversion.

### P2-T04 · Transactional publication

**Procedure.** Fail after revision creation but before audit and pointer change. Race two writers using the same expected revision.

**Pass condition.** Failure leaves no partial release. At most one writer wins. Readers see a single complete revision and retained history.

### P2-T05 · Privacy and integrity

**Procedure.** Read and edit user A's records under user B's scoped queries. Archive a referenced variant. Duplicate a bookmark.

**Pass condition.** No private data crosses owners. Snapshots survive. A bookmark remains unique for the pair.

### P2-T06 · Pool and generation

**Procedure.** Regenerate sqlc bindings, execute concurrent reads above a small test pool limit and cancel waiting requests. Review plans for lookup, filtering and owner history.

**Pass condition.** No generated drift, checked-out count returns to baseline, cancellation finishes, and observed plans and index rationale are documented.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Migration history, schema comparison, constraint results, rollback proof, pool counters and representative query plans.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P3.
