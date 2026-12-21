# P3 acceptance · ConnectRPC and Go service foundation

[Implementation brief](../PHASES/PHASES-3.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P3.md` and keep this file as the acceptance contract.

## Setup

Disposable catalogue with a known variant, an absent ID, a zero, an unset metric, a long stable identifier and a malformed input set.

**Scope.** N3–N5, N8, M02. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P3-T01 · Generated contract

**Procedure.** Generate both languages twice and compare outputs. Run Buf lint and compare a temporary removed field against a local baseline.

**Pass condition.** Generation is stable, lint passes and the incompatible change is detected. The initial baseline is retained.

### P3-T02 · Round trip

**Procedure.** Use the generated TypeScript client through the development proxy and the production-like Caddy path.

**Pass condition.** Both return identical ID, revision, units, exact price, known zero and absent field. No HTML response on RPC paths.

### P3-T03 · Invalid input

**Procedure.** Submit a negative page size, page size 101, unknown variant and invalid field combination.

**Pass condition.** Invalid arguments are rejected. Unknown ID gives a safe not-found result. No internal stack or SQL is returned.

### P3-T04 · Readiness and cancellation

**Procedure.** Interrupt the isolated database, cancel a delayed lookup and recover the database.

**Pass condition.** Liveness stays responsive, required readiness fails and recovers, cancelled work releases its connection within the configured timeout.

### P3-T05 · Diagnostics

**Procedure.** Trace a success, rejection and controlled server error. Add synthetic secret markers to test inputs.

**Pass condition.** Each log is valid JSON with correlation ID, outcome and duration. No secret marker or private payload appears.

### P3-T06 · Access boundary

**Procedure.** Attempt a private method without identity and an unfinished method through the public client.

**Pass condition.** No protected data or side effects. Incomplete operations never report fabricated success.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Contract diff, generated-client transcript, redacted log sample, route checks and failure recovery timings.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P4.
