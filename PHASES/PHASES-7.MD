# P7 · Discovery and comparison

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Finish the public browse and compare journey from a published catalogue to a defensible comparison.

| Planning field | Value |
|---|---|
| Entry | [P6 gate](../TESTS/TESTS-6.MD) recorded PASS |
| Requirements | M03, M04, UX1–UX3, D3–D8, N1, N2 |
| Planned effort | 12% · 74% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P6 passed. Load its approved release and a separate controlled fixture set for deterministic checks.

Read [TESTS-7.MD](../TESTS/TESTS-7.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Complete home, manufacturer directory, hardware explorer and product detail pages. Display product class, dependencies, source dates, operating modes and available offers. Link facts to usable references.

2. Implement query normalization, indexed filters, stable sorting, facet counts and pagination against a single release. Persist non-sensitive filter state in the URL and recover malformed links safely.

3. Implement comparison tray, add/remove, replace choice, clear and sharable public IDs. Validate count, distinctness, visibility and profile associations on the server.

4. Add side-by-side specification tables, difference mode and charts with accessible value tables. Compare performance and cost ratios only on a shared basis. Show why a ratio was omitted.

5. Ensure cached lists and details reconcile after publication. Publish the comparison snapshot contract for P9 exports. Do not present unfinished export controls as working.

## Deliverables

Working discovery pages, typed public requests, accessible compare flow, consistency checks and an initial search latency measurement.

## Exit and handoff

P8 reuses these facts, unit conversions and eligibility helpers. P9 adds file export.

Record the result in `docs/evidence/P7.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P8 · Recommendation engine and explanations](PHASES-8.MD).
