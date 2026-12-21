# P3 · ConnectRPC and Go service foundation

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Prove a browser-to-Go-to-PostgreSQL round trip through a shared, versioned contract.

| Planning field | Value |
|---|---|
| Entry | [P2 gate](../TESTS/TESTS-2.MD) recorded PASS |
| Requirements | N3–N5, N8, M02 |
| Planned effort | 8% · 30% cumulative only on PASS |
| Owner | Codex implements and verifies |

## Starting conditions

P2 passed. Use the P0.3 method matrix and database adapters. The client may be a minimal integration harness.

Read [TESTS-3.MD](../TESTS/TESTS-3.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. Define versioned protobuf services and data contracts using explicit units, optional fields, timestamps, money and typed error details. Define pagination, idempotency and revision preconditions. Freeze retired field names and numbers.

2. Configure Buf lint, dependency locks, compatibility checking and deterministic Go and TypeScript generation. Select one policy for generated outputs and verify it in CI.

3. Mount Connect-Go on the same relative route served by Caddy and proxied by Vite. Implement one read-only catalogue lookup from fixtures, health and readiness. Return an explicit unavailable or unimplemented error for incomplete methods.

4. Add structured slog JSON, request IDs, safe error mapping, time budgets, validation, bounded message size, panic recovery and context cancellation. Deny protected operations by default until P5.

5. Establish the generated browser transport and typed query boundary. Map schema presence faithfully. Document which checks belong to P5 authentication and P6 domain publishing.

## Deliverables

Versioned contract package, generation workflow, minimal generated-client journey, validation matrix and transport tests.

## Exit and handoff

P4 consumes the same generated types and real fixture lookup. No separate handwritten copy of the API schema.

Record the result in `docs/evidence/P3.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P4 · Frontend foundation and design system](PHASES-4.MD).
