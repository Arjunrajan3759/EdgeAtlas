# P5 acceptance · Accounts, sessions and access controls

[Implementation brief](../PHASES/PHASES-5.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P5.md` and keep this file as the acceptance contract.

## Setup

Two ordinary accounts A and B, one administrator, one unverified identity, disposable HTTPS host, test clock and test-only mailbox.

**Scope.** M01, M07, UX5, N5, N8. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P5-T01 · Positive journey

**Procedure.** Register, verify, sign in, update preferences, change password, sign out and log in with the replacement credential.

**Pass condition.** Old password and old sessions fail. New credential works. Unverified user cannot use private workspace.

### P5-T02 · Lifetime

**Procedure.** Check cookie attributes in HTTPS. Rotate pre-auth ID on login, wait past 30 idle minutes and simulate 24 hours with intervening activity.

**Pass condition.** HttpOnly, Secure, SameSite=Lax and host scope present. Prior ID and both expired sessions fail on the next protected call.

### P5-T03 · Single use

**Procedure.** Try reset at 16 minutes and verification at 25 hours. Race two submissions of one fresh reset token. Compare recovery for existing and absent addresses.

**Pass condition.** Expired actions fail, exactly one recovery succeeds and public recovery responses do not disclose registration.

### P5-T04 · Access and origin

**Procedure.** Exercise guest, A, B and admin against profile, role and status changes. Remove CSRF proof or use an untrusted origin. Attempt last-admin removal.

**Pass condition.** Zero unauthorized writes or disclosures. Cross-origin and missing proof requests fail. At least one active administrator remains.

### P5-T05 · Rate and loss

**Procedure.** With defaults, issue five failed account attempts within 15 minutes and test the next. Repeat across accounts to the source limit. Interrupt Redis, then reconnect.

**Pass condition.** Excess attempts are throttled with a bounded retry indication. Protected calls fail closed during loss and recover with a valid session.

### P5-T06 · Privacy

**Procedure.** Sign out A, sign in B in the same tab and complete a delayed A request. Inspect logs, browser storage and cache.

**Pass condition.** No A data appears for B. No session secret in persistent JS storage or logs. No plaintext passwords or raw reset tokens in ordinary records.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Permission results, sanitized cookie attributes, expiry and throttle evidence, local mailbox counts and outage results.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P6.
