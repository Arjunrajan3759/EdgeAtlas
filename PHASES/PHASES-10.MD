# P10 · Release verification and operator handoff

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Deliver a reproducible release that a second operator can deploy without editing the application.

| Planning field | Value |
|---|---|
| Entry | [P9 gate](../TESTS/TESTS-9.MD) recorded PASS |
| Requirements | M01–M07, N1–N8 |
| Planned effort | 6% · 97% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P9 passed. Record the candidate revision, pinned dependencies, migration level, catalogue release and intended target envelope.

Read [TESTS-10.MD](../TESTS/TESTS-10.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Rebuild in a clean workspace with only documented prerequisites. Run all quality checks, contract drift checks, migrations, unit, integration and browser suites. Exercise regression gates P1–P9 against the candidate.

2. Run performance, privacy and recovery scenarios. Review API and worker pool limits, queue depth, disk, backup size and memory budget. Measure with a 2 CPU, 6 GB envelope where feasible and disclose any difference.

3. Build immutable AMD64 and ARM64 artifacts. Smoke-test both using native or explicitly labelled emulated runs. Include image digests, component inventory, license notes, known limitations and configuration template.

4. Test restoration to an empty isolated deployment and simulate an incompatible release. Write forward recovery and rollback instructions, including actions for lost Redis, database outages and failed migrations.

5. Prepare operator guide with exact tested commands, supported platforms, DNS, TLS, sender configuration, first administrator, monitoring, encrypted backup custody and cost checks. Update README to distinguish verified features from planned ones.

6. Perform a handoff rehearsal from the guide. Record defects with severity and retests. Issue a release recommendation without publishing a remote release unless authorized.

## Deliverables

Candidate manifest, regression and load reports, restore proof, sanitized operator runbook, rollback drill and signed-off local readiness statement.

## Exit and handoff

P11 needs the operator's actual provisioned environment and authorization. Local readiness is independent of public availability.

Record the result in `docs/evidence/P10.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P11 · Oracle deployment and production verification](PHASES-11.MD).
