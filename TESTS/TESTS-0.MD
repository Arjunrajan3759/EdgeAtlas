# P0 acceptance · Planning and design review

[Implementation brief](../PHASES/PHASES-0.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P0.md` and keep this file as the acceptance contract.

## Setup

Requirements documents, a spreadsheet or hand calculations and three manufacturer records. No application or deployment required.

**Scope.** M01–M07, D1–D10, R1–R6, N1–N8. Use document inspection and manual traces. Do not create application code.

## Required checks

### P0-T01 · Scope coverage

**Procedure.** Trace all seven modules, five hardware classes, three roles and eight NFRs to their phase and test IDs.

**Pass condition.** Zero missing owners, undefined core roles or unassigned mandatory behaviors.

### P0-T02 · Model walkthrough

**Procedure.** Trace a Raspberry Pi AI HAT+ with 13 and 26 TOPS variants, a Hailo-8 M.2 host dependency and a Jetson development kit with mode-dependent claims. Use manufacturer references and label missing data.

**Pass condition.** The HAT maps to one family and two variants. An accelerator is not standalone. A software change need not create a new hardware edition. Document assumptions.

### P0-T03 · Mode contradiction

**Procedure.** Use a synthetic board with 15 TOPS at 10 W and 40 TOPS at 25 W. Require ≥30 TOPS and ≤15 W.

**Pass condition.** Excluded. No profile meets both. Typical draw alone yields unverified for an otherwise eligible profile with a strict cap.

### P0-T04 · Ranking arithmetic

**Procedure.** Manually evaluate the three SPECS.MD variants at 60/40 and after the ₹30,000 filter.

**Pass condition.** B, C, A at 60, 60, 40. After filtering, B and A at 60 and 40. Include calculations and tie rule.

### P0-T05 · Data and interfaces

**Procedure.** Inspect every proposed relation and mutation against the field and service checklists. Follow a guest export and an admin publish end to end. Trace both P0.5 journeys including mobile, sign-in return, failure and empty states.

**Pass condition.** Each durable field has type, constraints and owner. Every mutation specifies actor, failure outcome and retries. Guest downloads are scoped. Both screen flows and their recovery paths are complete.

### P0-T06 · Delivery boundaries

**Procedure.** Record decisions about free capacity, sender, backup custody and faculty approval. Compare the workspace change list with the start.

**Pass condition.** Unknowns have an owner and verification phase. No claims of confirmed capacity. Zero application files, active infrastructure or real credentials created.

## Exit decision

- Require **6/6** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Requirements trace, worked examples, reference URLs, data and API reviews, UX map and open-decision register.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P1.
