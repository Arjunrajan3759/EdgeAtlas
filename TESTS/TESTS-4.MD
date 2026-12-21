# P4 acceptance · Frontend foundation and design system

[Implementation brief](../PHASES/PHASES-4.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P4.md` and keep this file as the acceptance contract.

## Setup

Chromium and Firefox at 360×800, 768×1024 and 1440×900. Two themes, controlled delayed and failed responses, one real lookup.

**Scope.** UX1, UX2, UX5, N2, N4. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P4-T01 · Rendering matrix

**Procedure.** Exercise home, fixture detail and shared primitives across 2 browsers × 3 widths × 2 themes.

**Pass condition.** All 12 combinations usable. No clipped controls or page-level horizontal overflow. Only designated comparison regions may scroll.

### P4-T02 · Keyboard

**Procedure.** Navigate header, filters and dialog with keyboard only. Close with Escape and return focus. Inspect accessible labels and chart alternative.

**Pass condition.** Visible focus, sensible order, correct restoration, labelled controls and no color-only information.

### P4-T03 · Read deduplication

**Procedure.** Mount two consumers of one uncached key, then change to a second key while the first is delayed.

**Pass condition.** One initial request for identical simultaneous keys. A late first response never overwrites the active selection.

### P4-T04 · State transitions

**Procedure.** Use a controlled clock through fresh and stale periods. Force empty results, offline state, server error and recovery.

**Pass condition.** No redundant fresh fetch, stale data remains visible during refresh, errors offer recovery and a genuine empty response is distinct.

### P4-T05 · Static build

**Procedure.** Load a nested route directly and refresh in production-like Caddy. Request an invalid RPC and a missing asset. Search built assets for synthetic secret canaries.

**Pass condition.** Valid route loads. No HTML fallback for API or missing asset. Zero private values in the client.

## Exit decision

- Require **5/5** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Browser matrix, representative desktop and mobile captures, component results, network counts and keyboard notes.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P5.
