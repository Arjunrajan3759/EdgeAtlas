# P8 · Recommendation engine and explanations

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Rank only products that meet the stated requirements and make each decision reproducible.

| Planning field | Value |
|---|---|
| Entry | [P7 gate](../TESTS/TESTS-7.MD) recorded PASS |
| Requirements | M05, R1–R6, N1 |
| Planned effort | 10% · 84% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P7 passed. Use the shared catalogue release reader, units and source evidence. Freeze scoring version 1 before implementation.

Read [TESTS-8.MD](../TESTS/TESTS-8.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Build a pure Go evaluator with explicit inputs for time, catalogue release, candidate facts, market, user requirements and scoring version. Keep the frontend responsible for input and presentation.

2. Classify each single operating profile against hard limits, host, software, interfaces and price. Aggregate to the three variant outcomes. Explain every failure or unknown with evidence or missing field.

3. Select common comparison criteria per R3–R4. Calculate deterministic normalized benefits and costs. Keep precision until display, pick one eligible profile per variant and paginate only after ranking.

4. Implement requirement controls, default and custom weights, validation, a reset action and separate match, uncertain and excluded sections. Provide clear next steps on an empty result without relaxing constraints automatically.

5. Return selected profile, active/inactive criteria, original values and score contributions. Persist the exact replay payload through the P9 workspace contract. Document tie resolution and versioning.

6. Build table-driven tests including the fixed worksheet and randomized invariants. Capture evaluation and end-to-end latency independently.

## Deliverables

Versioned ranking engine, typed Evaluate response, explainable result pages, golden fixtures and an arithmetic audit.

## Exit and handoff

P9 saves these outputs immutably. Do not persist guest histories by default.

Record the result in `docs/evidence/P8.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P9 · Workspace and background processing](PHASES-9.MD).
