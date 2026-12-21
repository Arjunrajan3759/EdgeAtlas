# P11 · Oracle deployment and production verification

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Verify a real deployment within the approved free allocation and hand ongoing operations to the hosting friend.

| Planning field | Value |
|---|---|
| Entry | [P10 gate](../TESTS/TESTS-10.MD) recorded PASS |
| Requirements | N1–N8, M01–M07 |
| Planned effort | 3% · 100% cumulative only on PASS |
| Owner | Hosting operator with Codex verification support |

## Starting conditions

P10 candidate passed. Obtain operator confirmation of target, credentials through secure channels, authorized DNS and mail actions, maintenance window and rollback plan. Never infer access from this document.

Read [TESTS-11.MD](../TESTS/TESTS-11.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Operator checks current OCI Always Free eligibility in the home region, available ARM capacity, storage, bandwidth, backups and existing consumption. Confirm no billable extras. If unavailable, keep the local demo and mark cloud deployment blocked.

2. Operator provisions or identifies a supported Ubuntu ARM64 VM and restricts networking. Configure DNS, Caddy state, private volumes, non-repository secrets, approved email sender and monitored off-machine backups. Do not paste secrets into chat.

3. Verify artifact digests against P10. Preflight space and backups, run migrations once and bootstrap approved catalogue and administrator. Start via the tested Compose guide. Never seed test accounts into production.

4. Verify native ARM behavior, DNS, HTTPS, deep links, API, worker, session expiry, public and private journeys. Use approved temporary accounts and controlled addresses only. Restrict load trials to isolated staging or an explicitly approved window.

5. Observe health, queue depth, rejected Redis writes, certificate state, resource consumption and backup schedules. Validate restoration to a separate target. Record release identity, public URL, owner, rollback triggers and ongoing checks.

6. On a severe defect, stop rollout, preserve logs, notify operator and follow the authorized recovery plan. No destructive restoration against production without explicit authorization.

## Deliverables

Operator-verified launch record with redacted configuration, deployment evidence, recovery custody and last verified time. All release claims must match observation.

## Exit and handoff

Release v1 only after all gates pass. A temporary tunnel, screenshot, local run or operator intention cannot establish public deployment.

Record the result in `docs/evidence/P11.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. Record the operator handoff and maintenance responsibilities in the release notes.
