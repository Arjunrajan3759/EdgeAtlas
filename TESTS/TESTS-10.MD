# P10 acceptance · Release verification and operator handoff

[Implementation brief](../PHASES/PHASES-10.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P10.md` and keep this file as the acceptance contract.

## Setup

Fresh checkout, empty volumes, ≥30 verified products, fixed test queries, two browsers, controlled mail and backup target, two compatible artifact sets.

**Scope.** M01–M07, N1–N8. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P10-T01 · Reproducibility

**Procedure.** Install in a clean path containing spaces using documented steps and fresh volumes. Repeat startup, build and seed. Run CI-equivalent checks and every earlier mandatory regression.

**Pass condition.** No undocumented edits, missing files, duplicate seeds, generated drift or skipped mandatory regression. Record exact commit and dirty status.

### P10-T02 · Architecture

**Procedure.** Build and smoke both linux/amd64 and linux/arm64 with frontend, API, worker, PostgreSQL, Redis, fonts, PDF and image handlers.

**Pass condition.** Record build and run separately, including emulator or native host. Both complete the test journey. ARM64 production proof remains P11.

### P10-T03 · Performance

**Procedure.** Use ten concurrent clients, 15 s warm-up, then 60 s each of varied uncached search and recommendation RPCs, ≥200 measured requests per operation. Exclude warm-up. Sort timings and use the nearest-rank 95th percentile.

**Pass condition.** Each p95 <500 ms, zero unexpected errors. Record sample sizes, p50/p95/p99, runtime, CPU, memory, dataset and versions. Report slower runs too.

### P10-T04 · Browser acceptance

**Procedure.** Run guest explore/compare/export, member sign-in/save/rerun/logout, and administrator review/publish. Review mobile, desktop, both themes, keyboard and error recovery.

**Pass condition.** All mandatory journeys pass in Chromium and Firefox. No missing critical UI state or inaccessible primary action.

### P10-T05 · Security review

**Procedure.** Repeat invalid-session, role, origin, ownership and private-file tests in production-like settings. Inspect image layers, logs and source for credentials. Review dependency advisories.

**Pass condition.** Zero active secrets or unauthorized outcomes, no unresolved high or critical release defects. Document lower risks and handling.

### P10-T06 · Restore

**Procedure.** Back up a fixture with records and assets, restore to fresh volumes, compare row counts and file hashes and replay pending outbox. Simulate a bad release and restore prior compatible artifacts.

**Pass condition.** Encrypted copy is usable. Counts and sampled hashes agree, session invalidation works, no duplicate side effects. Backup age ≤24 h and restore ≤2 h once host is ready.

### P10-T07 · Handoff

**Procedure.** Have the operator or an independent clean session follow the guide using placeholders and local DNS. Compare runtime configuration to the manifest.

**Pass condition.** Zero source edits or hidden secrets required. Candidate and rollback digests, migration order, prerequisites and ownership are unambiguous.

## Exit decision

- Require **7/7** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Build digests, clean-install transcript, full regression status, raw timing summary, browser evidence, restore and rollback durations, risk register and operator checklist.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P11.
