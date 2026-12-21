# P2 · PostgreSQL schema and data access

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Persist distinct product editions, operating claims, ownership and revisions without losing the evidence behind a recommendation.

| Planning field | Value |
|---|---|
| Entry | [P1 gate](../TESTS/TESTS-1.MD) recorded PASS |
| Requirements | D1–D10, M02, M06, M07, N3, N6 |
| Planned effort | 10% · 22% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P1 passed. Use a fresh, dedicated PostgreSQL database and the P0.2 field dictionary.

Read [TESTS-2.MD](../TESTS/TESTS-2.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Implement ordered Goose migrations for catalogue identity, revisions, typed specifications, profile measurements, offers and evidence. Add accounts, private workspace, permissions, job, outbox, asset and audit structures. Keep later behavior out of this phase.

2. Apply foreign keys, uniqueness, nonnegative quantities, valid states, unit constraints, explicit nullable fields and ownership restrictions. Decide archival and deletion behavior using P0.2. Do not cascade away saved results.

3. Create pgxpool configuration with per-process limits and bounded waits. Implement parameterized sqlc queries grouped by use case. Keep generated files reproducible and encapsulate them behind adapters.

4. Define transaction helpers for publication, audit, saves and outbox. Prevent mixed-release reads or stale expected-version overwrites. Capture current and old evidence in the same data model.

5. Build deterministic fixtures for all five classes, two sellers, two revisions, mode mismatches, price boundaries, conflicting claims and two private users. Use isolated repeatable imports. Separate sample and production data.

6. Measure common query plans and document why indexes exist. Include safe migration recovery instructions. Check destructive recovery only on disposable databases.

## Deliverables

Schema, migrations, queries, generated database bindings, integration suite, fixture manifest and schema-to-spec crosswalk.

## Exit and handoff

P3 can call the data layer through narrow Go services. Do not expose SQL row types as RPC response definitions.

Record the result in `docs/evidence/P2.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P3 · ConnectRPC and Go service foundation](PHASES-3.MD).
