# P5 · Accounts, sessions and access controls

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Make private data and administration accessible only to the correct identity while keeping discovery public.

| Planning field | Value |
|---|---|
| Entry | [P4 gate](../TESTS/TESTS-4.MD) recorded PASS |
| Requirements | M01, M07, UX5, N5, N8 |
| Planned effort | 10% · 50% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P4 passed. Use an isolated Redis namespace and a local mail sink. P9 will replace the test delivery adapter with the full worker path.

Read [TESTS-5.MD](../TESTS/TESTS-5.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Implement registration, verification, login, logout, current user, account settings and password change/reset. Dispatch expiring email actions through a durable intent and use a controlled test adapter. Avoid live mail in routine tests.

2. Normalize account identities, hash passwords per ARCH.MD, protect single-use token digests, bound authentication concurrency and give generic recovery responses. Define an operator-only first-admin procedure without a default password.

3. Store opaque sessions in Redis, rotate identifiers, enforce idle and absolute deadlines, revoke on logout or credential change and check account status on every protected action. Fail closed on Redis loss.

4. Enforce same-origin defaults, pre-auth and authenticated CSRF checks, secure cookies, rate limits, safe headers and server-side access checks. Limit public routes deliberately. Protect the final administrator.

5. Wire actual account flows into Svelte, reset private queries on identity transitions and preserve safe return navigation. Cover session expiry and service interruptions without showing stale private state.

## Deliverables

Account journeys, permission matrix, Redis session lifecycle, test mail adapter, throttling and privacy tests.

## Exit and handoff

P6 uses real administrator checks. End-to-end external email remains an explicit P11 operator check.

Record the result in `docs/evidence/P5.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P6 · Catalogue, evidence and administration](PHASES-6.MD).
