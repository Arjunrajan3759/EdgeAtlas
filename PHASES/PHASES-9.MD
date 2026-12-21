# P9 · Workspace and background processing

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Make user saves durable and keep slow jobs outside the browser request path.

| Planning field | Value |
|---|---|
| Entry | [P8 gate](../TESTS/TESTS-8.MD) recorded PASS |
| Requirements | M01, M04, M06, M07, UX4–UX5, N3, N5 |
| Planned effort | 7% · 91% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P8 passed. Use an isolated Redis instance, private file volume, controlled mail sink, two users and separate guest contexts.

Read [TESTS-9.MD](../TESTS/TESTS-9.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Implement bookmark toggles, project membership, naming, saved comparisons, preferences and recommendation history. Preserve snapshot sources, mode, weights, inputs, result and timestamps. Provide an explicit rerun action.

2. Use per-item optimistic mutation ordering and cancellation for low-risk edits. Handle ambiguous network failures by refetching authoritative state. Keep administrative and credential actions pessimistic.

3. Complete the transactional outbox and Asynq dispatcher with lease recovery, bounded retries, queue metrics, expiry and a status API. Deduplicate on an owner-scoped operation key. Reconcile Redis loss from durable jobs.

4. Implement PDF rendering from the selected snapshot, background image validation/re-encoding, confirmed bulk imports, account mail delivery and cleanup. Keep file paths private. Test renderer fonts and Unicode. Retain the local mail sink for CI.

5. Guard each job, status and file by the originating guest or account. Apply rate limits. Keep an administrator view for failed jobs that never reveals private artifacts. Document operator retry and ambiguous-email procedures.

## Deliverables

Private workspace, functioning exports and mail flow, background image and import tasks, retry/cleanup tooling and queue recovery evidence.

## Exit and handoff

P10 tests the whole release from scratch, including every previously staged capability.

Record the result in `docs/evidence/P9.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P10 · Release verification and operator handoff](PHASES-10.MD).
