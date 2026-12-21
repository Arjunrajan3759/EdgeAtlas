# P11 acceptance · Oracle deployment and production verification

[Implementation brief](../PHASES/PHASES-11.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P11.md` and keep this file as the acceptance contract.

## Setup

Authorized OCI VM and external browser, real DNS, approved sender and test inbox, clean restore target, exact P10 artifact digests and approved test window.

**Scope.** N1–N8, M01–M07. Respect operator authorization. Record where checks ran and who verified them.

## Required checks

### P11-T01 · Cost and provenance

**Procedure.** Compare selected compute, volume totals, backups, egress and sender plan to current free limits. Match running image digests and architecture to P10.

**Pass condition.** Document eligibility and zero projected recurring charges for the current plan. No unapproved paid resources. Real native ARM64 evidence. Capacity failure is BLOCKED.

### P11-T02 · Ingress

**Procedure.** From an external authorized client open HTTP, HTTPS, a deep product link and the generated RPC. Inspect ingress rules and certificate ownership.

**Pass condition.** HTTP redirects to valid HTTPS. Product and API work on one origin. Only intended ingress is public. Data services remain private.

### P11-T03 · Live journey

**Procedure.** With approved identities search, compare, recommend, export, verify email, save, reopen and sign out. Inspect admin access and a permitted reversible test edit if authorized, otherwise verify audit and role views read-only.

**Pass condition.** All journeys return expected data and an actual approved email is received. PDF renders on ARM64. Revoked session denied. No test data leaks.

### P11-T04 · Durability

**Procedure.** Using an authorized maintenance window or isolated clone of the deployed host, restart application services, pause and resume worker and inspect data and queue.

**Pass condition.** Persistent data survives and queued work recovers. Record whether a clone was used. No unauthorized production interruption.

### P11-T05 · Performance and health

**Procedure.** Repeat N1 under approved conditions on the actual host or an isolated equivalent ARM64 target. Observe production health over 15 minutes at one sample per minute.

**Pass condition.** Separate search and ranking p95 <500 ms. All 15 scheduled health samples pass. No stuck jobs, memory exhaustion or unexpected errors. Identify exact target.

### P11-T06 · Backup and ownership

**Procedure.** Verify a real scheduled encrypted backup and restore to isolated storage. Check a saved comparison, sample asset and catalogue count. Confirm operator access to recovery instructions and keys separately.

**Pass condition.** Backup ≤24 h old, isolated restore ≤2 h once target exists, expected counts and hashes match. Independent recovery copy verified.

### P11-T07 · Closeout

**Procedure.** Reconcile all gate reports against the live candidate. Record URL, release ID, test date, hosting owner, limitations, unresolved risks and rollback route.

**Pass condition.** No skipped mandatory gate. No secrets in reports. Operator confirms handoff. Public status is explicitly recorded, with no uptime guarantee.

## Exit decision

- Require **7/7** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Operator attestation or direct observed evidence, public URL, time window, native architecture, resource/eligibility summary, TLS and mail results, health samples and recovery check.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. Declare release readiness only after operator verification.
