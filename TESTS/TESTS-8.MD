# P8 acceptance · Recommendation engine and explanations

[Implementation brief](../PHASES/PHASES-8.MD) · [Project index](../README.MD) · [Requirements](../SPECS.MD) · [Architecture](../ARCH.MD) · [Codex rules](../AGENTS.md)

**Initial state: NOT RUN.** This is a test plan. Write results to `docs/evidence/P8.md` and keep this file as the acceptance contract.

## Setup

Freeze UTC time and catalogue release. Use the three variants in SPECS.MD plus isolated host, software, freshness and profile cases.

**Scope.** M05, R1–R6, N1. Use isolated fixtures, clean up only test-owned resources and run relevant earlier regressions.

## Required checks

### P8-T01 · Golden calculation

**Procedure.** Evaluate A, B and C with 60% speed and 40% cost. Repeat after excluding C by budget and at page size one.

**Pass condition.** B=60, C=60, A=40, in that order. With the budget, B=60 and A=40. Pagination never changes scores. Absolute error ≤0.000001 before display rounding.

### P8-T02 · Mode and variant truth

**Procedure.** Use 15 TOPS/10 W and 40 TOPS/25 W for a ≥30 TOPS, ≤15 W request. Then add an eligible 30 TOPS/15 W profile. Add a second eligible profile.

**Pass condition.** Initially excluded, then exactly one confirmed variant. Boundaries are inclusive. Best profile wins. Equal profiles resolve by ID.

### P8-T03 · Unknown evidence

**Procedure.** Test known failure plus unknown in one profile, a separate unknown-only profile, missing host proof, typical-only power and stale INR pricing.

**Pass condition.** Known failure wins within a profile. If any other profile is unverified and none passes, the variant is unverified. No unknown proves a match.

### P8-T04 · Compatibility

**Procedure.** Require standalone operation with an add-on, native support with conversion only and ≥20 comparable TOPS on 13 and 26 editions.

**Pass condition.** Add-on and conversion fail their respective strict requirements. Only the 26 edition qualifies on performance.

### P8-T05 · Weights and coverage

**Procedure.** Try defaults, a single criterion, negative, >100, all-zero, non-finite values, missing metric on one eligible product, only constant metrics and zero watts.

**Pass condition.** Invalid values rejected. Defaults are 30/25/20/15/10. Common active weights renormalize. No available difference yields unranked results. No NaN, infinity or division by zero.

### P8-T06 · Invariants

**Procedure.** Run at least 100 seeded permutations of eligible rows, vary pages and duplicate offers. Replay the same captured inputs with the same clock.

**Pass condition.** Same ordered IDs and reasons across permutations. One result per variant. Scores stay between 0 and 100. Contributions sum to score within tolerance.

### P8-T07 · Explanations

**Procedure.** Force no matches, a single match, incomparable claims and a matched profile with a real trade-off.

**Pass condition.** No silent rule changes. Reasons link to matching evidence. Users can understand exclusions, missing data and dropped criteria.

## Exit decision

- Require **7/7** checks passed and no outstanding mandatory regression. A skipped, unobserved or inconclusive result cannot count as PASS.
- **Evidence.** Golden score table, fixture version, random seed, eligibility matrix, explanation examples and timing report.
- Record candidate, environment, actual observations, failures and retest IDs. Follow the [gate protocol](../AGENTS.md) for FAIL or BLOCKED. A failed or blocked gate prevents entry to P9.
