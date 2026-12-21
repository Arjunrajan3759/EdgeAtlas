# P4 · Frontend foundation and design system

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Deliver the static application shell, shared controls and data-state handling that every later feature will use.

| Planning field | Value |
|---|---|
| Entry | [P3 gate](../TESTS/TESTS-3.MD) recorded PASS |
| Requirements | UX1, UX2, UX5, N2, N4 |
| Planned effort | 10% · 40% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P3 passed. The generated client can retrieve one fixture through both ingress paths.

Read [TESTS-4.MD](../TESTS/TESTS-4.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Build the SvelteKit static layout and route map. Implement home, navigation, theme preference, focus management and responsive layout. Keep preview routes or fixtures clearly marked and separate from production results.

2. Define consistent type, spacing, contrast, units and icon labels for the onyx and white design. Build shared form controls, filter drawer, comparison tray, table, chart with text equivalent, dialog, alert, toast and skeleton states.

3. Use Svelte runes for local interaction state and TanStack Svelte Query for fetched records. Define normalized query keys, authentication boundary cleanup, abort handling, stale refresh and scoped invalidation. Avoid storing server results in parallel global state.

4. Connect one real catalogue fixture query. Configure Vite proxy and static production fallback. Preserve browser refresh and deep links. Keep all private settings out of compiled assets.

5. Add Vitest component coverage and Playwright smoke coverage. Provide a page/state map for loading, partial, empty, stale, permission denied, offline, recovered and error behavior.

## Deliverables

Theme and navigation, reusable controls, typed query client, fixture page and responsive accessibility checks.

## Exit and handoff

P5 plugs real authentication into these boundaries. Actual catalogue discovery is completed in P7.

Record the result in `docs/evidence/P4.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P5 · Accounts, sessions and access controls](PHASES-5.MD).
