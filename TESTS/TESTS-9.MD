# P9 acceptance · Workspace and background processing

[Implementation brief](../PHASES/PHASES-9.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P9.md` and keep this file as the acceptance contract.

## Setup

Two verified accounts, two guests, fixed clock, local sink, isolated queue, stubbed slow provider, 4-product comparison including ₹ and Unicode names.

**Scope.** M01, M04, M06, M07, UX4–UX5, N3, N5. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P9-T01 · Save and replay

**Procedure.** Save comparison and ranking, change an offer, archive a variant, restart services and reopen. Explicitly rerun after the change.

**Pass condition.** Original date, values and reasons survive. Rerun uses a new release. Projects and bookmarks remain unique per owner.

### P9-T02 · Optimistic concurrency

**Procedure.** Delay a successful bookmark by 2 seconds, then fail a separate change. Issue rapid opposite writes with reordered responses and simulate a lost reply.

**Pass condition.** First change visible before response. Failure restores only its own state. Final UI matches server after reconciliation, including sign-out in flight.

### P9-T03 · Asynchronous boundary

**Procedure.** Delay each test worker by 5 seconds. Request PDF, mail, image processing and confirmed import while polling status. Pause worker first.

**Pass condition.** Each accepted request returns a durable acknowledgement before worker completion, within 1 second on the local fixture. Pending state survives paused workers. No duplicate publication.

### P9-T04 · Export and privacy

**Procedure.** Generate a four-item PDF with long labels, ₹, sources and unavailable fields. Inspect all pages. Request another guest's job and file, advance 24 hours and run cleanup.

**Pass condition.** No clipping or false data. Only owner succeeds before expiry. Expired access denied even before cleanup. File eventually removed. Sixth guest export within 10 minutes is throttled.

### P9-T05 · Delivery

**Procedure.** Verify and reset accounts through local sink. Submit same operation twice. Test provider failure before send and an ambiguous acknowledgement after send.

**Pass condition.** Correct recipient and working expiring links. Duplicate requests yield one logical operation. Ambiguous sends are flagged or reconciled without blind repeated delivery.

### P9-T06 · Queue faults

**Procedure.** Interrupt Redis after business commit, kill worker during rendering, redeliver twice and exhaust attempts for a permanent failure. Reconcile after restart.

**Pass condition.** Accepted intent survives, at most one completed artifact per key, interrupted tasks recover and permanent failure stops after five attempts with a visible reason.

### P9-T07 · Uploads

**Procedure.** Try valid JPEG, PNG and WebP, misleading suffix, oversized bytes, >20 megapixels and a duplicate confirmed CSV import.

**Pass condition.** Valid derivatives render. Invalid media stays private, limits apply before costly work and duplicate import does not duplicate records.

## Exit decision

- Require **7/7** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Workspace replay proof, timing comparison, job trace, PDF visual review, expiry and isolation matrix, worker recovery and redacted mail results.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P10.
