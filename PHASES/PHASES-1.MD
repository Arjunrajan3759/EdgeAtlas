# P1 · Portable repository and development environment

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Make a fresh checkout predictable for Codex, local development and the future hosting operator.

| Planning field | Value |
|---|---|
| Entry | [P0 gate](../TESTS/TESTS-0.MD) recorded PASS |
| Requirements | N4, N7, N8 |
| Planned effort | 7% · 12% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P0 design review has passed. The owner has authorized implementation. Inspect the actual worktree and applicable instructions before creating any files.

Read [TESTS-1.MD](../TESTS/TESTS-1.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Inventory the Git root, existing files, OS, Docker Compose, Go, Node, pnpm, Buf, sqlc and Goose. Select mutually compatible, supported versions and record them. Preserve existing work.

2. Establish one Go module for the API and worker, a static SvelteKit TypeScript project, shared contract directory and database/infra paths. Pin dependencies, commit lockfiles and choose one documented root task interface.

3. Create environment templates with placeholders, validated configuration, development overrides and ignored local secrets. Derive service discovery from Compose. Do not embed laptop paths, credentials or externally bound ports.

4. Create Compose definitions for Caddy, API, worker, PostgreSQL and Redis. Give each process a minimal honest readiness signal. Use named volumes for durable storage. Bootstrap only the foundation, with no domain endpoints or fabricated jobs.

5. Provide repeatable setup, start, status, logs, stop, build, format, lint and test workflows. Include an isolated CI job, cache-independent builds and a second-port example. Keep temporary tests separate from development data.

6. Record image support for linux/amd64 and linux/arm64. Perform cross-build checks now. Reserve native production verification for P11.

## Deliverables

Pinned manifests, example configuration, build and Compose files, smoke tests, CI and an actual quick start with exact commands verified from a new checkout.

## Exit and handoff

P2 obtains a reachable disposable database. Early health endpoints may be minimal but cannot claim readiness for later features.

Record the result in `docs/evidence/P1.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P2 · PostgreSQL schema and data access](PHASES-2.MD).
