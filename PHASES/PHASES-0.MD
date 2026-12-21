# P0 · Planning and design review

[Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Goal.** Turn the agreed P0.1 baseline into an implementable design. Keep this phase documentation-only.

| Planning field | Value |
|---|---|
| Entry | Design baseline available |
| Requirements | M01–M07, D1–D10, R1–R6, N1–N8 |
| Planned effort | 5% · 5% cumulative only on PASS |
| Owner | Codex drafts, project lead owns decisions |

## Starting conditions

The owner has selected the stack and Oracle Always Free. The original academic proposal named PHP and MySQL. Record that discrepancy without inferring faculty approval.

Read [TESTS-0.MD](../TESTS/TESTS-0.MD) before work. Capture the starting revision and existing changes. Record unresolved prerequisites separately from tasks that can proceed.

## Work sequence

1. **P0.1 · Scope.** Reconcile the product journey, seven modules, public/member/admin matrix, launch dataset and exclusions with SPECS.MD. Preserve established decisions. Log new defaults and unresolved external assumptions.

2. **P0.2 · Data dictionary.** Produce a relational diagram and field dictionary for each record group in ARCH.MD. Specify type, key, nullability, unit, allowed state, source, ownership, delete behavior and index rationale. Cover catalogue releases, fact links, unique variants, outbox, replay and Redis key families. No SQL yet.

3. **P0.3 · RPC contracts.** Write a method matrix with actor, inputs, outputs, pagination, units, errors, idempotency and permission checks. Decide how job status and temporary downloads work. No generated files.

4. **P0.4 · Ranking.** Work through the golden example and the failure cases in the paired plan by hand. Resolve any ambiguity about compatible profiles, equivalent measurements or ties in a dated design decision.

5. **P0.5 · UX.** Diagram home → explore → details → comparison → export and find a board → ranked result → save. Include guest sign-in return path, private workspace, admin review, mobile, errors and no matches.

6. **P0.6 · Operations.** Map data sensitivity, origin boundaries, secret inventory without values, failure responses, costs and the owner of backup, restore and DNS. Document ARM64 and WSL constraints.

7. **P0.7 · Review.** Link each requirement to an implementation phase and acceptance check. Separate implementation blockers from operator or academic dependencies, and record the reviewed design revision.

## Deliverables

A design packet in docs/design/ with a data dictionary, service matrix, ranking worksheet, screen flows, deployment assumptions and decision register. The kit already supplies P0.1. Do not repeat it verbatim.

## Exit and handoff

P1 may start only within the owner's authorized scope. Cloud provisioning and live email remain outside planning.

Record the result in `docs/evidence/P0.md` using the [gate protocol](../AGENTS.md). Include the individual test IDs, observed results, evidence, deviations and next action. After PASS the next brief is [P1 · Portable repository and development environment](PHASES-1.MD).
