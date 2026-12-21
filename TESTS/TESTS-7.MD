# P7 acceptance · Discovery and comparison

[Implementation brief](../PHASES/PHASES-7.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P7.md` and keep this file as the acceptance contract.

## Setup

30+ real variants and an isolated set of 45 deterministic fixtures with name ties, aliases, unknown fields and mixed metrics.

**Scope.** M03, M04, UX1–UX3, D3–D8, N1, N2. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P7-T01 · Lookup

**Procedure.** Search by maker, family, model, alias, partial case-insensitive name and part number. Combine two makers with a RAM minimum and two required interfaces.

**Pass condition.** Expected IDs match a manually specified fixture list. OR within makers, AND across groups, both required interfaces present.

### P7-T02 · Pagination

**Procedure.** Request 45 records at the default size. Navigate next, back, reload and direct link. Sort repeated prices, ties and missing values.

**Pass condition.** Pages contain 20, 20 and 5 unique entries. No overlap or omission. Unknown last, ties stable, state retained.

### P7-T03 · Compare limits

**Procedure.** Attempt 1, 2, 3, 4 and 5 selections plus duplicates and unpublished IDs through both client and service.

**Pass condition.** Only 2–4 distinct published items accepted. Fifth offers replacement. No private records returned.

### P7-T04 · Measurement alignment

**Procedure.** Compare a matched 40 FPS at 10 W pair, zero power, mixed precision, dense/sparse, board/chip scope, mismatched modes and mismatched model shapes.

**Pass condition.** Only aligned pair produces 4 FPS/W. No misleading ratios, winner badge or shared chart for incompatible metrics. Original values and reasons visible.

### P7-T05 · Usability

**Procedure.** Compare four mixed-class products at mobile and desktop widths with keyboard, dark and light themes. Open references and clear filters.

**Pass condition.** Host dependency warning, labelled values and accessible navigation. No page overflow. Source references correspond to displayed revisions.

### P7-T06 · Revalidation

**Procedure.** Publish a price change during an active browser session, force a refresh and replay rapid search edits with network delay.

**Pass condition.** Current results refresh, stale responses never replace newer searches, and a comparison contains one consistent release.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Deterministic expected-ID lists, browser run, screenshots of both comparable and mixed-class cases, measured initial search timings.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P8.
