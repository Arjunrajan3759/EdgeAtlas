# P1 acceptance · Portable repository and development environment

[Implementation brief](../PHASES/PHASES-1.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P1.md` and keep this file as the acceptance contract.

## Setup

Two clean directories including a path with spaces, WSL2 or Linux, fresh test volumes and a changed HTTP binding. Use synthetic configuration.

**Scope.** N4, N7, N8. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P1-T01 · Clean start

**Procedure.** Follow only the documented setup from a clean checkout, then repeat from the second path with a different host port.

**Pass condition.** All five service processes start without editing source. The browser shell and API health respond. No dependency on an untracked parent directory.

### P1-T02 · Configuration

**Procedure.** Remove one required secret, use a malformed database endpoint and then restore valid configuration.

**Pass condition.** Invalid configurations fail clearly without leaking the supplied values. Recovery requires configuration changes only.

### P1-T03 · Isolation and persistence

**Procedure.** Write a disposable marker to a dedicated test database. Stop and recreate containers without deleting volumes. Inspect published ports.

**Pass condition.** Marker survives. Production-like configuration exposes only intended ingress. No public PostgreSQL or Redis binding.

### P1-T04 · Toolchain

**Procedure.** Run format, lint, TypeScript and Go checks from fresh dependency installation. Build AMD64 and ARM64 targets.

**Pass condition.** No failures, no lockfile drift, no architecture-specific binaries accidentally copied. Identify emulation, build and runtime evidence separately.

### P1-T05 · CI and hygiene

**Procedure.** Review staged and tracked files for credentials and runtime data. Run the pipeline or its isolated local equivalent twice.

**Pass condition.** Zero real secrets, host paths or tracked volumes. Both runs pass with no unexplained tracked changes. Flag hosted CI as unverified if run only locally.

## Exit decision

- Require **5/5** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Setup transcript, redacted service and port list, toolchain matrix, build results and clean checkout differences.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P2.
