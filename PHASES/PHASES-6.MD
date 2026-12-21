# P6 · Catalogue, evidence and administration

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Publish a verified hardware catalogue a user can trust and an administrator can maintain.

| Planning field | Value |
|---|---|
| Entry | [P5 gate](../TESTS/TESTS-5.MD) recorded PASS |
| Requirements | M02, M07, D1–D10, N3, N5 |
| Planned effort | 12% · 62% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P5 passed. A named administrator, reviewed source policy, typed schema and disposable draft workspace are available.

Read [TESTS-6.MD](../TESTS/TESTS-6.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Build administrator views for manufacturer, family, variant, profile, offer, compatibility, reference, lifecycle and revision management. Include account suspension and role controls with audit entries.

2. Implement draft validation, explicit review, atomic publishing, stale edit rejection, revision history and archival. Use typed evidence links and show exactly which fact is disputed. Avoid remote requests to imported URLs.

3. Provide a documented CSV layout, preview and duplicate detection, with controlled confirmation and validation at commit. Keep preview separate from publication. Use bounded small imports or an explicit test adapter until bulk dispatch in P9.

4. Curate at least 30 distinct variants from at least five manufacturers, covering all five hardware classes across real records or separately identified test fixtures. Prefer current manufacturer data and include lesser-known vendors. Record exact URLs, units and retrieval times. Do not infer missing details.

5. Document a reproducible catalogue import, evidence coverage report, data license and attribution notes. Use permitted product media or a neutral placeholder. Finish queued image processing in P9.

6. Provide public read methods for released data and invalidate changed public queries. Keep drafts and private sources out of public output.

## Deliverables

Admin screens, revision workflow, import preview, source-backed seed release, public read model and data audit. If reliable sources cannot be accessed, report the exact shortfall.

## Exit and handoff

P7 consumes only published real data. Synthetic fixtures never satisfy the launch count.

Record the result in `docs/evidence/P6.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P7 · Discovery and comparison](PHASES-7.MD).
